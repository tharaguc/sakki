package main

import (
	"strings"
	"testing"
)

func TestRunInit(t *testing.T) {
	var out strings.Builder
	if err := run([]string{"init", "zsh"}, strings.NewReader(""), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "bindkey") {
		t.Errorf("キー割り当てがない: %q", out.String())
	}
}

func TestRunErrorsPrintNothing(t *testing.T) {
	for _, args := range [][]string{
		nil,
		{"init"},
		{"init", "bash"},
		{"unknown"},
		{"pick", "--shell=zsh", "--histfile="},
		{"pick", "--shell=zsh", "--histfile=" + t.TempDir() + "/none"},
		{"pick", "--shell=zsh", "--histfile=", "--session"},
	} {
		var out strings.Builder
		if err := run(args, strings.NewReader(""), &out); err == nil {
			t.Errorf("%q: エラーにならない", args)
		}
		if out.Len() != 0 {
			t.Errorf("%q: 標準出力に出ている: %q", args, out.String())
		}
	}
}

func TestRunVersion(t *testing.T) {
	var out strings.Builder
	if err := run([]string{"--version"}, strings.NewReader(""), &out); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "sakki "+version+"\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
