package main

import (
	"path/filepath"
	"testing"
)

func TestShelf(t *testing.T) {
	d := filepath.Join(t.TempDir(), "saved")
	s := openShelf(d)
	if len(s.list()) != 0 {
		t.Fatal("not empty at first")
	}
	a, err := s.keep("", " The comet\n\nIt came back. ")
	if err != nil || a.Title != "The comet" || a.Words != 5 {
		t.Fatal(a, err)
	}
	if b, _ := s.keep("", "The comet\n\nIt came back."); b.ID != a.ID || len(s.list()) != 1 {
		t.Error("kept twice")
	}
	if b, _ := s.keep(a.ID, "The comet\n\nIt went away."); b.ID != a.ID || len(s.list()) != 1 {
		t.Error("a change made a second one")
	}
	if b, _ := s.keep("../../bad", "Another"); b.ID == "../../bad" || len(s.list()) != 2 {
		t.Error("took a made-up id", b)
	}
	s = openShelf(d) // as after starting again
	if k, ok := s.get(a.ID); !ok || k.Text != "The comet\n\nIt went away." || !s.has(" Another") || s.list()[0].Text != "" {
		t.Error("lost after starting again", k)
	}
	if s.drop(a.ID) != nil || s.drop("../settings") != nil || len(openShelf(d).list()) != 1 {
		t.Error("not removed")
	}
	if _, err := s.keep("", " \n"); err == nil {
		t.Error("kept nothing")
	}
}
