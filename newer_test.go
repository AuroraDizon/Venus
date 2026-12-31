package main

import "testing"

func TestNewest(t *testing.T) {
	for in, want := range map[string]string{
		`{"name":"Venus 0.8.1 (PC 0.6.1)","tag_name":"v0.8.1","assets":[{"name":"Venus.apk"},{"name":"Venus.exe"}]}`: "0.6.1",
		`{"name":"Venus 0.9.0","tag_name":"v0.9.0","assets":[{"name":"Venus.exe"}]}`:                                "0.9.0",
		`{"name":"Venus 0.9.0","tag_name":"v0.9.0","assets":[{"name":"Venus.apk"}]}`:                                "",
	} {
		if v, err := newest([]byte(in)); v != want || err != nil {
			t.Errorf("%s: %q %v", in, v, err)
		}
	}
	if _, err := newest([]byte("<html>")); err == nil {
		t.Error("that was no answer")
	}
	if !newerThan("0.10.0", "0.9.9") || newerThan("0.6.1", "0.6.1") || newerThan("0.6", "0.6.1") {
		t.Error("versions")
	}
}
