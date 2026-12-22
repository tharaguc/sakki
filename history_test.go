package main

import (
	"slices"
	"testing"
)

func TestParseZshHistory(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"空", "", nil},
		{"時刻付き", ": 1700000001:0;echo one\n: 1700000002:12;echo two\n", []string{"echo one", "echo two"}},
		{"コマンドだけ", "echo one\necho two\n", []string{"echo one", "echo two"}},
		{"両方の混在", "echo one\n: 1700000002:0;echo two\n", []string{"echo one", "echo two"}},
		{"末尾の改行なし", "echo one", []string{"echo one"}},
		{"空行は無視", "\n: 1700000001:0;\necho one\n", []string{"echo one"}},
		{"コロンで始まるコマンド", ": > demo.txt\n", []string{": > demo.txt"}},
		{"セミコロンを含む", ": 1700000001:0;echo a; echo b\n", []string{"echo a; echo b"}},
		{"複数行", ": 1700000001:0;for i in 1 2\\\ndo echo $i\\\ndone\necho next\n", []string{"for i in 1 2\ndo echo $i\ndone", "echo next"}},
		{"行継続の\\を残す", "echo a \\\\\n  b\n", []string{"echo a \\\n  b"}},
		{"末尾の\\に足された空白を除く", "echo a\\ \necho b\n", []string{`echo a\`, "echo b"}},
		{"途中で切れた複数行", "echo a\\\n", []string{"echo a\n"}},
		// 「テ」はE3 83 86。83と86が変換の対象になる
		{"日本語", "echo \xe3\x83\xa3\x83\xa6\n", []string{"echo テ"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseZshHistory([]byte(tt.in)); !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseSession(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"空", "", nil},
		{"履歴なしのprint -N", "\x00", nil},
		{"改行と日本語", "a\nb\x00echo テ\x00", []string{"a\nb", "echo テ"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseSession([]byte(tt.in)); !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLatestUnique(t *testing.T) {
	got := latestUnique([]string{"a", "b", "a", "c"})
	if want := []string{"c", "a", "b"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
