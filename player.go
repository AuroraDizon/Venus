package main

// Reading a text aloud: one side makes the sound of the next pieces, the other plays them.

import (
	"context"
	"math"
	"sort"
	"sync"
	"time"
)

type job struct {
	id     int
	text   string
	pieces []piece
	next   func() // what comes after its end, such as the next page
	inside bool   // started in Venus's own window
}

// now is what is being read, for the window and the small player.
type now struct {
	K      string  `json:"k"`
	Job    int     `json:"job"`
	Active bool    `json:"active"`
	Paused bool    `json:"paused"`
	Waking bool    `json:"waking"` // the voice isn't there yet
	Piece  [2]int  `json:"piece"`
	Word   [2]int  `json:"word"`
	Part   float64 `json:"part"` // how much of the text was read
	Err    string  `json:"err,omitempty"`
	inside bool
}

type player struct {
	voices *speaker
	voice  func() (id string, speed float64)
	tell   func(now) // must not call back into the player

	mu     sync.Mutex
	job    *job
	jobs   int
	at     int // the piece being read
	place  now
	paused bool
	stop   context.CancelFunc
	turn   int
	wake   chan struct{}
}

func newPlayer(v *speaker, voice func() (string, float64), tell func(now)) *player {
	return &player{voices: v, voice: voice, tell: tell, wake: make(chan struct{}, 1)}
}

// read begins a text, at a place in it. false when there's nothing in it to say.
func (p *player) read(text string, from int, inside bool) bool {
	return p.readJob(&job{text: text, inside: inside}, from)
}

// readOn reads, and then calls next instead of stopping.
func (p *player) readOn(text string, from int, next func()) bool {
	return p.readJob(&job{text: text, next: next}, from)
}

func (p *player) readJob(j *job, from int) bool {
	l := split(j.text)
	if len(l) == 0 {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.jobs++
	j.id, j.pieces = p.jobs, l
	p.job = j
	p.begin(p.job.pieceAt(from))
	return true
}

func (j *job) pieceAt(place int) int {
	i := sort.Search(len(j.pieces), func(i int) bool { return j.pieces[i].to > place })
	return min(i, len(j.pieces)-1)
}

// begin starts at a piece; the lock is held.
func (p *player) begin(at int) {
	if p.stop != nil {
		p.stop()
	}
	ctx, stop := context.WithCancel(context.Background())
	p.stop, p.at, p.paused = stop, at, false
	p.turn++
	p.put(func(n *now) {
		x := p.job.pieces[at]
		*n = now{Active: true, Waking: true, Piece: [2]int{x.from, x.to}, Word: [2]int{x.from, x.from}, Part: p.job.part(x.from)}
	})
	go p.run(ctx, p.turn, p.job, at)
}

func (j *job) part(place int) float64 {
	return float64(place) / float64(max(1, j.pieces[len(j.pieces)-1].to))
}

// put changes what is told about the reading; the lock is held.
func (p *player) put(f func(*now)) {
	f(&p.place)
	p.place.K, p.place.Paused = "now", p.paused
	if p.job != nil {
		p.place.Job, p.place.inside = p.job.id, p.job.inside
	}
	p.tell(p.place)
}

func (p *player) state() (now, *job) {
	p.mu.Lock()
	defer p.mu.Unlock()
	n := p.place
	n.K = "now"
	return n, p.job
}

func (p *player) end() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.finish("")
}

func (p *player) finish(err string) {
	if p.stop != nil {
		p.stop()
		p.stop = nil
	}
	p.turn++
	p.paused = false
	if p.place.Active {
		p.put(func(n *now) { n.Active, n.Waking, n.Err = false, false, err })
	}
}

func (p *player) pause(on bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.place.Active || p.paused == on {
		return
	}
	p.paused = on
	p.put(func(*now) {})
	p.nudge()
}

func (p *player) toggle() {
	n, _ := p.state()
	p.pause(!n.Paused)
}

// onward leaves the reading going while the next page is fetched; the lock is held.
func (p *player) onward() {
	if p.stop != nil {
		p.stop()
		p.stop = nil
	}
	p.turn++
	p.put(func(n *now) { n.Waking = true })
	go p.job.next()
}

func (p *player) nudge() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

// skip goes so many sentences on or back. Back, in the middle of one, first goes to its beginning.
func (p *player) skip(by int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.place.Active {
		return
	}
	x := p.job.pieces[p.at]
	if by < 0 && len(x.words) > 3 && p.place.Word[0] >= x.words[3].from {
		by++
	}
	if p.at+by >= len(p.job.pieces) {
		if p.job.next != nil {
			p.onward()
		} else {
			p.finish("")
		}
		return
	}
	p.begin(max(0, p.at+by))
}

func (p *player) seek(place int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.place.Active {
		p.begin(p.job.pieceAt(place))
	}
}

// again takes up another voice or speed, from the sentence being read.
func (p *player) again() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.place.Active {
		was := p.paused
		p.begin(p.at)
		if was {
			p.paused = true
			p.put(func(*now) {})
		}
	}
}

type sound struct {
	i        int
	a        []int16
	hz       int
	from, to int // where the voice is in it
}

func (p *player) run(ctx context.Context, turn int, j *job, at int) {
	voice, speed := p.voice()
	made := make(chan sound, 2)
	go func() {
		defer close(made)
		for i := at; i < len(j.pieces); i++ {
			x := &j.pieces[i]
			a, hz := p.voices.say(x.say, voice, speed, func() bool { return ctx.Err() != nil })
			if ctx.Err() != nil {
				return
			}
			if hz == 0 {
				made <- sound{i: -1}
				return
			}
			from, to := voiced(a)
			// Kokoro leaves a different silence each time: keep a little, and add our own
			lead, trail := hz*4/100, hz*6/100
			lo, hi := max(0, from-lead), min(len(a), to+trail)
			b := make([]int16, hi-lo, hi-lo+int(x.rest/speed*float64(hz)))
			for k, v := range a[lo:hi] {
				b[k] = int16(math.Max(-1, math.Min(1, float64(v))) * 32767)
			}
			b = b[:cap(b)]
			if silent {
				clear(b)
			}
			select {
			case made <- sound{i, b, hz, from - lo, to - lo}:
			case <-ctx.Done():
				return
			}
		}
	}()
	var out *output
	defer func() {
		if out != nil {
			out.close()
		}
	}()
	mine := func(f func()) bool {
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.turn != turn {
			return false
		}
		f()
		return true
	}
	for {
		var s sound
		var ok bool
		select {
		case s, ok = <-made:
		default:
			if !mine(func() { p.put(func(n *now) { n.Waking = true }) }) {
				return
			}
			select {
			case s, ok = <-made:
			case <-ctx.Done():
				return
			}
		}
		if !ok {
			mine(func() {
				if j.next != nil {
					p.onward()
				} else {
					p.finish("")
				}
			})
			return
		}
		if s.i < 0 {
			mine(func() { p.finish("The voice couldn’t be started.") })
			return
		}
		if len(s.a) == 0 {
			continue
		}
		x := &j.pieces[s.i]
		if !mine(func() {
			p.at = s.i
			p.put(func(n *now) {
				n.Waking, n.Piece, n.Word, n.Part = false, [2]int{x.from, x.to}, [2]int{x.from, x.from}, j.part(x.from)
			})
		}) {
			return
		}
		for { // a new voice was chosen while it's quiet
			var paused bool
			if !mine(func() { paused = p.paused }) {
				return
			}
			if !paused {
				break
			}
			select {
			case <-ctx.Done():
				return
			case <-p.wake:
			}
		}
		tries, skip, held := 0, 0, false
		last, since := -1, time.Now()
		for {
			if ctx.Err() != nil {
				return
			}
			if out == nil { // the first time, or the speaker was unplugged: go on through another
				if tries++; tries > 40 {
					mine(func() { p.finish("Windows has no speaker to play this on.") })
					return
				}
				if out = openOutput(s.hz); out == nil || !out.play(s.a[skip:]) {
					if out != nil {
						out.close()
						out = nil
					}
					pause(ctx, 250*time.Millisecond)
					continue
				}
				held, last, since = false, -1, time.Now()
			} else if last < 0 && skip == 0 && tries == 0 {
				tries = 1
				if !out.play(s.a) {
					out.close()
					out = nil
					continue
				}
				held, since = false, time.Now()
			}
			var paused bool
			if !mine(func() { paused = p.paused }) {
				return
			}
			if paused != held {
				out.pause(paused)
				held, since = paused, time.Now()
			}
			pos := out.place()
			if pos < 0 || !held && pos == last && time.Since(since) > 3*time.Second {
				skip = min(len(s.a)-1, skip+max(0, last))
				out.close()
				out = nil
				continue
			}
			if pos != last {
				last, since = pos, time.Now()
			}
			if skip+pos >= len(s.a) {
				break
			}
			if !held {
				if n := s.to - s.from; n > 0 {
					a, b := x.wordAt(math.Max(0, math.Min(1, float64(skip+pos-s.from)/float64(n))))
					if !mine(func() {
						if p.place.Word != [2]int{a, b} {
							p.put(func(n *now) { n.Word, n.Part = [2]int{a, b}, j.part(a) })
						}
					}) {
						return
					}
				}
			}
			wait := 25 * time.Millisecond
			if held {
				wait = time.Hour
			}
			t := time.NewTimer(wait)
			select {
			case <-ctx.Done():
			case <-p.wake:
			case <-t.C:
			}
			t.Stop()
		}
	}
}

func pause(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}
