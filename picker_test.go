package main

import (
	"strings"
	"testing"
)

func TestDecodeKey(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want key
		n    int
	}{
		{"文字", "ab", key{keyRune, 'a'}, 1},
		{"日本語", "あ", key{keyRune, 'あ'}, 3},
		{"日本語の途中", "\xe3\x81", key{}, 0},
		{"Enter", "\r", key{kind: keyEnter}, 1},
		{"Ctrl+C", "\x03", key{kind: keyCancel}, 1},
		{"上", "\x1b[A", key{kind: keyUp}, 3},
		{"下（アプリケーションモード）", "\x1bOB", key{kind: keyDown}, 3},
		{"Escは続きを待つ", "\x1b", key{}, 0},
		{"未対応の並びは読み飛ばす", "\x1b[200~x", key{}, 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, n := decodeKey([]byte(tt.in)); got != tt.want || n != tt.n {
				t.Errorf("got %v, %d; want %v, %d", got, n, tt.want, tt.n)
			}
		})
	}
}

func typeQuery(p *picker, s string) {
	for _, r := range s {
		p.handle(key{keyRune, r})
	}
}

func TestPickerSelect(t *testing.T) {
	items := []string{"git status", "echo こんにちは", "git push"}
	tests := []struct {
		name  string
		query string
		keys  []keyKind
		want  string
		ok    bool
		done  bool
	}{
		{"最新を選ぶ", "", []keyKind{keyEnter}, "git status", true, true},
		{"下へ移動", "", []keyKind{keyDown, keyEnter}, "echo こんにちは", true, true},
		{"端で止まる", "", []keyKind{keyDown, keyDown, keyDown, keyDown, keyEnter}, "git push", true, true},
		{"複数の語で絞る", "PUSH git", []keyKind{keyEnter}, "git push", true, true},
		{"日本語で絞る", "にち", []keyKind{keyEnter}, "echo こんにちは", true, true},
		{"一致なしのEnterは何もしない", "zzz", []keyKind{keyDown, keyEnter}, "", false, false},
		{"クリアして選ぶ", "zzz", []keyKind{keyClear, keyEnter}, "git status", true, true},
		{"キャンセル", "git", []keyKind{keyCancel}, "", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newPicker(items)
			typeQuery(p, tt.query)
			var got string
			var ok, done bool
			for _, k := range tt.keys {
				got, ok, done = p.handle(key{kind: k})
			}
			if got != tt.want || ok != tt.ok || done != tt.done {
				t.Errorf("got %q, %v, %v; want %q, %v, %v", got, ok, done, tt.want, tt.ok, tt.done)
			}
		})
	}
}

func TestRenderScrolls(t *testing.T) {
	p := newPicker([]string{"cmd-a", "cmd-b", "cmd-c", "cmd-d"})
	for range 3 {
		p.handle(key{kind: keyDown})
	}
	out := p.render(40, 4)
	if strings.Contains(out, "cmd-b") || !strings.Contains(out, "> cmd-d") {
		t.Errorf("選択中の行までスクロールしていない: %q", out)
	}
}

func TestDisplayLine(t *testing.T) {
	if got, want := displayLine("a\n\tb\x1b[2J\u009b"), "a↵ b\ufffd[2J\ufffd"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		in    string
		limit int
		want  string
	}{
		{"abc", 3, "abc"},
		{"abcd", 3, "ab…"},
		{"あいう", 6, "あいう"},
		{"あいう", 5, "あい…"},
		{"あいう", 4, "あ…"},
		{"abc", 0, ""},
	}
	for _, tt := range tests {
		if got := truncate(tt.in, tt.limit); got != tt.want {
			t.Errorf("truncate(%q, %d) = %q, want %q", tt.in, tt.limit, got, tt.want)
		}
	}
}
