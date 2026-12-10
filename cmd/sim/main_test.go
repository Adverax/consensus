package main

import (
	"bytes"
	"strings"
	"testing"
)

func exec(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestExitCodes(t *testing.T) {
	if code, out, _ := exec("-seed", "42"); code != 0 || !strings.HasPrefix(out, "PASS seed=42 ") {
		t.Errorf("seed 42: %d %q", code, out)
	}
	for name, args := range map[string][]string{
		"bad flag":         {"-nope"},
		"no arguments":     {},
		"unknown mode":     {"-mode", "slow"},
		"seed and mode":    {"-seed", "1", "-mode", "quick"},
		"unknown scenario": {"-seed", "1", "-scenario", "nope"},
		"zero seeds":       {"-mode", "quick", "-seeds", "0"},
		"stray argument":   {"-seed", "1", "extra"},
	} {
		if code, _, _ := exec(args...); code != 2 {
			t.Errorf("%s: exit %d, want 2", name, code)
		}
	}
}

func TestModeRunIsRepeatable(t *testing.T) {
	code, a, _ := exec("-mode", "quick", "-seeds", "5", "-base", "100")
	_, b, _ := exec("-mode", "quick", "-seeds", "5", "-base", "100")
	if code != 0 || a != b || !strings.Contains(a, "base=100 seeds=5") {
		t.Errorf("%d\n%s\n%s", code, a, b)
	}
}
