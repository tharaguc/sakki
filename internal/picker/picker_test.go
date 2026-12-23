package picker

import (
	"slices"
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
			p := newPicker(items, "")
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
	p := newPicker([]string{"cmd-a", "cmd-b", "cmd-c", "cmd-d"}, "")
	for range 3 {
		p.handle(key{kind: keyDown})
	}
	out := p.render(40, 4)
	if strings.Contains(out, "cmd-b") || !strings.Contains(out, "> cmd-d") {
		t.Errorf("選択中の行までスクロールしていない: %q", out)
	}
}

func TestToCells(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		terms []string
		want  string
	}{
		{"制御文字を無害にする", "a\n\tb\x1b[2J\u009b", nil, "a↵ b\ufffd[2J\ufffd"},
		{"大文字と小文字を区別しない", "Git push", []string{"git"}, "<Git> push"},
		{"すべての一致", "aXa", []string{"a"}, "<a>X<a>"},
		{"重なりとつながり", "abcd", []string{"ab", "bc"}, "<abc>d"},
		{"日本語", "echo 日本語", []string{"本"}, "echo 日<本>語"},
	}
	mark := strings.NewReplacer("\x1b[1;33m", "<", "\x1b[22;39m", ">")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mark.Replace(styled(toCells(tt.in, tt.terms))); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestInitialQuery(t *testing.T) {
	p := newPicker([]string{"git status", "ls", "git push"}, "git\n\x1bpu")
	if got := string(p.query); got != "git pu" {
		t.Errorf("query = %q", got)
	}
	if got, ok, _ := p.handle(key{kind: keyEnter}); !ok || got != "git push" {
		t.Errorf("got %q, %v", got, ok)
	}
}

func TestWrapCells(t *testing.T) {
	tests := []struct {
		name     string
		in       string
		limit    int
		maxLines int
		want     []string
	}{
		{"1行", "abc", 5, 3, []string{"abc"}},
		{"折り返し", "abcdefg", 3, 3, []string{"abc", "def", "g"}},
		{"全角は幅2", "あいう", 5, 3, []string{"あい", "う"}},
		{"改行", "a\nb", 5, 3, []string{"a↵", "b"}},
		{"改行の印が幅を超える", "abc\nd", 3, 3, []string{"abc", "↵", "d"}},
		{"収まらない", "abcdefg", 3, 2, []string{"abc", "de…"}},
		{"行数が多い", "a\nb\nc\nd", 5, 2, []string{"a↵", "b↵…"}},
		{"ちょうど収まる", "abcdef", 3, 2, []string{"abc", "def"}},
		{"狭すぎる", "abc", 1, 2, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, line := range wrapCells(toCells(tt.in, nil), tt.limit, tt.maxLines) {
				got = append(got, styled(line))
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRenderPreview(t *testing.T) {
	long := "echo " + strings.Repeat("x", 50) + "END"
	p := newPicker([]string{long}, "")
	if out := p.render(40, previewMinRows); !strings.Contains(out, "END") {
		t.Errorf("全文が出ていない: %q", out)
	}
	if out := p.render(40, previewMinRows-1); strings.Contains(out, "END") {
		t.Errorf("低い画面で全文が出ている: %q", out)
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
