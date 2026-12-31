package main

import "testing"

func TestTargetURLSupportsLegacyForms(t *testing.T) {
	cases := [][]string{{"ssh://example/repo"}, {"-url=ssh://example/repo"}, {"-url", "ssh://example/repo"}}
	for _, args := range cases {
		got, err := targetURL(args)
		if err != nil || got != "ssh://example/repo" {
			t.Fatalf("targetURL(%v) = %q, %v", args, got, err)
		}
	}
}
