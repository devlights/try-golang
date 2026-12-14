package main

import (
	"runtime/debug"
	"slices"
	"testing"
)

func TestVCSInfo(t *testing.T) {
	var (
		info *debug.BuildInfo
		ok   bool
	)
	if info, ok = debug.ReadBuildInfo(); !ok {
		t.Fatal("BuildInfo が利用できない")
	}

	var (
		rev string
	)
	for s := range slices.Values(info.Settings) {
		if s.Key == "vcs.revision" {
			rev = s.Value
			break
		}
	}

	if rev == "" {
		t.Fatal("vcs.revision が空")
	}

	t.Logf("vcs.revision: %s", rev)
}
