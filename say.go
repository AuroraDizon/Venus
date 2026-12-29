package main

// The voices: Kokoro, on this PC's own processor. Nothing that is read leaves the PC.

import (
	"encoding/binary"
	"math"
	"sync"
	"time"
)

const sayFrom = "https://huggingface.co/csukuangfj/kokoro-multi-lang-v1_0/resolve/8da34122463e59320677a45b8b86ff182ba07c82/"

var sayFiles = []modelFile{
	{"say", "tokens.txt", sayFrom, 687, "6ebb6bb288f20f3ae8d004d3c2ca27697da27c037d75e81a60e2a6a663f95425"},
	{"say", "espeak-ng-data/en_dict", sayFrom, 166944, "71bd330ba8a2e3e8076e631508208ef49449d6147c17b7bd2b4b1e1468292e35"},
	{"say", "espeak-ng-data/intonations", sayFrom, 2040, "3f8af65fd3eda9759a10f021d61361c120871f463515229c925995c7f90918cc"},
	{"say", "espeak-ng-data/lang/gmw/en", sayFrom, 140, "4605d5330801de3641c6e366d15f129ea1f5ffbce8722642aba01ace07ab9c83"},
	{"say", "espeak-ng-data/lang/gmw/en-GB-x-rp", sayFrom, 249, "d0625af7f58561b1b8cf96fd7f93eee6553bcb3eadb9020ae0757bf96e5115e5"},
	{"say", "espeak-ng-data/lang/gmw/en-US", sayFrom, 257, "41534c2a22df5dd4f1052ff9e1a33a3ea7bff5a26b5c02bdad5ba8ddb7524704"},
	{"say", "espeak-ng-data/phondata", sayFrom, 550424, "4e0288957874029a8c3c9f41a8f517ad4bf18127046decbdd4b9d1d6807ce3a3"},
	{"say", "espeak-ng-data/phonindex", sayFrom, 39074, "3ca7b8fa3b42624e4b0f152707e7a39245fce569aa99ea47c055d9e622fcf0c4"},
	{"say", "espeak-ng-data/phontab", sayFrom, 55796, "886f3fa402cb0ba73d483aa8ad000af47a6b7cc06293c75a97913fba68a530f6"},
	{"say", "lexicon-us-en.txt", sayFrom, 5956885, "7daaab53a181be9885b853a8582bf1838186317e5dadacbcef9c426d6fa0da14"},
	{"say", "lexicon-gb-en.txt", sayFrom, 6366635, "c4cbb37316f62210dff52718a7afcaae24f50c032cc75ab47ae67b831d1049e7"},
	{"say", "voices.bin", sayFrom, 28200960, "1c5a5b983d3d50d8586d437a51f3faa2da7919ce76a013c081e65671a3447c29"},
	{"say", "model.onnx", sayFrom, 325560556, "b40f62b166ac8164b0627ef48a0b358eda0985e272fb03ef5252e7206305da11"},
}

type sayVoice struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Group string `json:"group"`
	About string `json:"about"`
	n     int    // its place in Kokoro
	gb    bool
}

const (
	britMen   = "British men"
	britWomen = "British women"
	usMen     = "American men"
	usWomen   = "American women"
	accents   = "With an accent"
)

// The first one is what Venus starts with.
var sayVoices = []sayVoice{
	{"george", "George", britMen, "", 26, true},
	{"fable", "Fable", britMen, "", 25, true},
	{"lewis", "Lewis", britMen, "", 27, true},
	{"daniel", "Daniel", britMen, "", 24, true},
	{"emma", "Emma", britWomen, "", 21, true},
	{"isabella", "Isabella", britWomen, "", 22, true},
	{"alice", "Alice", britWomen, "", 20, true},
	{"lily", "Lily", britWomen, "", 23, true},
	{"michael", "Michael", usMen, "", 16, false},
	{"fenrir", "Fenrir", usMen, "", 14, false},
	{"puck", "Puck", usMen, "", 18, false},
	{"echo", "Echo", usMen, "", 12, false},
	{"eric", "Eric", usMen, "", 13, false},
	{"liam", "Liam", usMen, "", 15, false},
	{"onyx", "Onyx", usMen, "", 17, false},
	{"adam", "Adam", usMen, "", 11, false},
	{"santa", "Santa", usMen, "", 19, false},
	{"heart", "Heart", usWomen, "warm", 3, false},
	{"bella", "Bella", usWomen, "lively", 2, false},
	{"nicole", "Nicole", usWomen, "almost a whisper", 6, false},
	{"sarah", "Sarah", usWomen, "", 9, false},
	{"aoede", "Aoede", usWomen, "", 1, false},
	{"kore", "Kore", usWomen, "", 5, false},
	{"nova", "Nova", usWomen, "", 7, false},
	{"alloy", "Alloy", usWomen, "", 0, false},
	{"sky", "Sky", usWomen, "", 10, false},
	{"jessica", "Jessica", usWomen, "", 4, false},
	{"river", "River", usWomen, "", 8, false},
	{"siwis", "Siwis", accents, "French woman", 30, false},
	{"dora", "Dora", accents, "Spanish woman", 28, false},
	{"alex", "Alex", accents, "Spanish man", 29, false},
	{"sara", "Sara", accents, "Italian woman", 35, false},
	{"nicola", "Nicola", accents, "Italian man", 36, false},
	{"alpha", "Alpha", accents, "Indian woman", 31, true},
	{"omega", "Omega", accents, "Indian man", 33, true},
	{"kumo", "Kumo", accents, "Japanese man", 41, false},
}

func voiceOf(id string) sayVoice {
	for _, v := range sayVoices {
		if v.ID == id {
			return v
		}
	}
	return sayVoices[0]
}

type speaker struct {
	m    *models
	mu   sync.Mutex
	tts  *reader
	gb   bool
	used time.Time
}

const mostNatural = 1.3 // above this the voices swallow words, so the finished sound is sped up instead

// say makes the sound of a sentence. gone tells whether anybody still wants it.
func (s *speaker) say(text, voice string, speed float64, gone func() bool) ([]float32, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if gone() {
		return nil, 0
	}
	v := voiceOf(voice)
	if !s.open(v) {
		return nil, 0
	}
	speed = math.Max(minSpeed, math.Min(maxSpeed, speed))
	own := math.Min(speed, mostNatural)
	a, hz := s.tts.say(text, v.n, float32(own))
	if hz != 0 && speed > own {
		a = faster(a, speed/own, hz)
	}
	return a, hz
}

// open wakes a voice; the lock is held.
func (s *speaker) open(v sayVoice) bool {
	s.used = time.Now()
	if s.tts != nil && s.gb != v.gb {
		s.tts.close()
		s.tts = nil
	}
	if s.tts == nil {
		s.tts, s.gb = openReader(s.m, v.gb), v.gb
	}
	return s.tts != nil
}

// warm has the voice ready before it's needed.
func (s *speaker) warm(voice string) {
	if s.m.ready() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.open(voiceOf(voice))
	}
}

// rest gives the memory back when nothing was read for a while.
func (s *speaker) rest(after time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tts != nil && time.Since(s.used) > after {
		s.tts.close()
		s.tts = nil
	}
}

// faster shortens speech without raising its pitch: it lays windows closer together, each moved
// a little to where it fits what came before (WSOLA).
func faster(a []float32, k float64, hz int) []float32 {
	win, seek := hz*30/1000, hz*8/1000
	hop := win / 2
	if k <= 1 || len(a) < 4*win {
		return a
	}
	out := make([]float32, 0, int(float64(len(a))/k)+win)
	out = append(out, a[:hop]...)
	tail := a[hop:win] // what would have come next
	for n := 1; ; n++ {
		at := int(float64(n*hop) * k)
		if at+seek+win > len(a) {
			break
		}
		best, top := at, math.Inf(-1)
		for p := max(0, at-seek); p <= at+seek; p += 2 {
			var c, e float64
			for i := 0; i < hop; i += 3 {
				x := float64(a[p+i])
				c += x * float64(tail[i])
				e += x * x
			}
			if c /= math.Sqrt(e + 1e-9); c > top {
				best, top = p, c
			}
		}
		for i := 0; i < hop; i++ {
			f := float32(.5 - .5*math.Cos(math.Pi*float64(i)/float64(hop)))
			out = append(out, tail[i]*(1-f)+a[best+i]*f)
		}
		tail = a[best+hop : best+win]
	}
	return append(out, tail...)
}

func wav(a []float32, hz int) []byte {
	b := make([]byte, 0, 44+len(a)*2)
	b = append(b, "RIFF"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(36+len(a)*2))
	b = append(b, "WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(hz))
	b = binary.LittleEndian.AppendUint32(b, uint32(hz*2))
	b = append(b, "\x02\x00\x10\x00data"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(a)*2))
	for _, v := range a {
		b = binary.LittleEndian.AppendUint16(b, uint16(int16(math.Max(-1, math.Min(1, float64(v)))*32767)))
	}
	return b
}
