//go:build !fake

package main

import (
	"runtime"

	sherpa "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"
)

type reader struct{ t *sherpa.OfflineTts }

func openReader(m *models, gb bool) *reader {
	c := sherpa.OfflineTtsConfig{MaxNumSentences: 1, SilenceScale: .2}
	k := &c.Model.Kokoro
	k.Model, k.Voices, k.Tokens = m.at("say", "model.onnx"), m.at("say", "voices.bin"), m.at("say", "tokens.txt")
	k.DataDir, k.LengthScale = m.at("say", "espeak-ng-data"), 1
	k.Lexicon, k.Lang = m.at("say", "lexicon-us-en.txt"), "en-us"
	if gb {
		k.Lexicon, k.Lang = m.at("say", "lexicon-gb-en.txt"), "en-gb-x-rp"
	}
	c.Model.NumThreads, c.Model.Provider = threads(), "cpu"
	t := sherpa.NewOfflineTts(&c)
	if t == nil {
		return nil
	}
	return &reader{t}
}

func (r *reader) say(text string, voice int, speed float32) ([]float32, int) {
	a := r.t.Generate(text, voice, speed)
	if a == nil {
		return nil, 0
	}
	return a.Samples, a.SampleRate
}

func (r *reader) close() { sherpa.DeleteOfflineTts(r.t) }

func threads() int { return max(2, min(8, runtime.NumCPU()/2)) }
