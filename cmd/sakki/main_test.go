package main

import (
	"strings"
	"testing"
)

func TestRunInit(t *testing.T) {
	for name, want := range map[string]string{"zsh": "bindkey", "fish": "bind "} {
		var out strings.Builder
		if err := run([]string{"init", name}, strings.NewReader(""), &out); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), want) {
			t.Errorf("%s: キー割り当てがない: %q", name, out.String())
		}
	}
}

func TestRunSetupUsesLoginShell(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("ZDOTDIR", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	tests := []struct {
		login, want string
		ok          bool
	}{
		{"/bin/zsh", ".zshrc", true},
		{"/opt/homebrew/bin/fish", "config.fish", true},
		{"/bin/bash", "", false},
		{"", "", false},
	}
	for _, tt := range tests {
		t.Setenv("SHELL", tt.login)
		var out strings.Builder
		err := run([]string{"setup"}, strings.NewReader("n\n"), &out)
		if (err == nil) != tt.ok || !strings.Contains(out.String(), tt.want) {
			t.Errorf("SHELL=%q: %v, %q", tt.login, err, out.String())
		}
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
		{"pick", "--shell=zsh", "--histfile=", "--session-times"},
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
