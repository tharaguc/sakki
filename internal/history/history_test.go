package history

import (
	"slices"
	"testing"
)

func TestParseZsh(t *testing.T) {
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
			if got := cmds(ParseZsh([]byte(tt.in))); !slices.Equal(got, tt.want) {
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
			if got := cmds(ParseSession([]byte(tt.in), false)); !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func cmds(entries []Entry) []string {
	var out []string
	for _, e := range entries {
		out = append(out, e.Cmd)
	}
	return out
}

func TestTimes(t *testing.T) {
	tests := []struct {
		name string
		got  []Entry
		want []Entry
	}{
		{"zsh", ParseZsh([]byte(": 1700000001:5;a\\\nb\nc\n")), []Entry{{"a\nb", 1700000001}, {"c", 0}}},
		{"zshの大きすぎる時刻", ParseZsh([]byte(": 99999999999999999999:0;a\n")), []Entry{{"a", 0}}},
		{"fish", ParseFish([]byte("- cmd: a\n  when: 1700000001\n  paths:\n    - x\n- cmd: b\n- cmd: c\n  when: 1700000003\n")), []Entry{{"a", 1700000001}, {"b", 0}, {"c", 1700000003}}},
		{"fishの空のコマンドの時刻は捨てる", ParseFish([]byte("- cmd: a\n  when: 1\n- cmd: \n  when: 2\n")), []Entry{{"a", 1}}},
		{"今のシェル", ParseSession([]byte("1700000001;a; b\nc\x00;d\x00\x00"), true), []Entry{{"a; b\nc", 1700000001}, {"d", 0}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !slices.Equal(tt.got, tt.want) {
				t.Errorf("got %v, want %v", tt.got, tt.want)
			}
		})
	}
}

func TestLatestUnique(t *testing.T) {
	got := LatestUnique([]Entry{{"a", 1}, {"b", 2}, {"a", 3}, {"c", 0}})
	if want := []Entry{{"c", 0}, {"a", 3}, {"b", 2}}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
