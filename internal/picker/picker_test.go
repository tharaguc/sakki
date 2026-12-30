package picker

import (
	"slices"
	"strings"
	"testing"

	"github.com/tharaguc/sakki/internal/history"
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
		{"未対応の並びは読み飛ばす", "\x1b[15~x", key{}, 5},
		{"貼り付けの始まり", "\x1b[200~x", key{kind: keyPasteStart}, 6},
		{"PageUp", "\x1b[5~", key{kind: keyPageUp}, 4},
		{"PageDown", "\x1b[6~", key{kind: keyPageDown}, 4},
		{"左", "\x1b[D", key{kind: keyLeft}, 3},
		{"右（アプリケーションモード）", "\x1bOC", key{kind: keyRight}, 3},
		{"Home", "\x1b[1~", key{kind: keyHome}, 4},
		{"End", "\x1b[F", key{kind: keyEnd}, 3},
		{"Ctrl+A", "\x01", key{kind: keyHome}, 1},
		{"Ctrl+E", "\x05", key{kind: keyEnd}, 1},
		{"Ctrl+W", "\x17", key{kind: keyDeleteWord}, 1},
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
			p := newPicker(entries(items...), "", 0)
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
	p := newPicker(entries("cmd-a", "cmd-b", "cmd-c", "cmd-d"), "", 0)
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
	p := newPicker(entries("git status", "ls", "git push"), "git\n\x1bpu", 0)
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
	p := newPicker(entries(long), "", 0)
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

func TestQueryEditing(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
		pos  int
	}{
		{"途中に入れる", "gt\x1b[Di", "git", 2},
		{"途中の文字を消す", "gxit\x1b[D\x1b[D\x7f", "git", 1},
		{"先頭と末尾", "it\x01g\x05!", "git!", 4},
		{"端で止まる", "a\x1b[D\x1b[D\x1b[D\x7fb\x1b[C\x1b[C\x1b[Cc", "bac", 3},
		{"1語消す", "git push\x17", "git ", 4},
		{"後ろの空白ごと1語消す", "git push  \x17", "git ", 4},
		{"カーソルより後ろは残す", "git push\x1b[D\x1b[D\x17", "git sh", 4},
		{"空で1語消す", "\x17", "", 0},
		{"全部消してから打つ", "abc\x1b[D\x15x", "x", 1},
		{"日本語", "日語\x1b[D本", "日本語", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newPicker(entries("git push"), "", 0)
			var in decoder
			in.feed(p, []byte(tt.in))
			if got := string(p.query); got != tt.want || p.pos != tt.pos {
				t.Errorf("got %q, %d; want %q, %d", got, p.pos, tt.want, tt.pos)
			}
		})
	}
}

func TestPaste(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
		done bool
	}{
		{"改行で選ばない", "\x1b[200~git\rpush\nx\x1b[201~", "git push x", false},
		{"前後の改行は取り除く", "\x1b[200~git push\r\n\x1b[201~", "git push", false},
		{"操作のキーとして扱わない", "\x1b[200~a\x03\x07\x15\x1bb\x1b[201~", "ab", false},
		{"カーソル位置に入れる", "ad\x1b[D\x1b[200~bc\x1b[201~", "abcd", false},
		{"貼り付けのあとのEnterは効く", "\x1b[200~git\x1b[201~\r", "git", true},
		{"終わりの印が来るまで待つ", "\x1b[200~git\r\r\x03", "", false},
	}
	for _, tt := range tests {
		// どこで切れて届いても同じ結果になる
		for size := 1; size <= len(tt.in); size++ {
			p := newPicker(entries("git push"), "", 0)
			var in decoder
			var done bool
			for b := range slices.Chunk([]byte(tt.in), size) {
				_, _, done = in.feed(p, b)
			}
			if got := string(p.query); got != tt.want || done != tt.done {
				t.Errorf("%s（%dバイトずつ）: got %q, %v; want %q, %v", tt.name, size, got, done, tt.want, tt.done)
			}
		}
	}
}

func TestPageMove(t *testing.T) {
	p := newPicker(entries(strings.Split("a b c d e f g h", " ")...), "", 0)
	p.render(40, 5) // 一覧は3行
	for i, step := range []struct {
		kind keyKind
		want int
	}{{keyPageDown, 3}, {keyPageDown, 6}, {keyPageDown, 7}, {keyPageUp, 4}, {keyPageUp, 1}, {keyPageUp, 0}} {
		p.handle(key{kind: step.kind})
		if p.cursor != step.want {
			t.Errorf("%d回目: cursor = %d, want %d", i+1, p.cursor, step.want)
		}
	}
}

func TestVisibleQuery(t *testing.T) {
	tests := []struct {
		name  string
		query string
		pos   int
		limit int
		want  string
		col   int
	}{
		{"収まる", "abc", 1, 5, "abc", 1},
		{"末尾を見せる", "abcdefgh", 8, 5, "defgh", 5},
		{"先頭を見せる", "abcdefgh", 0, 5, "abcde", 0},
		{"全角の途中で切らない", "日本語", 3, 5, "本語", 4},
		{"幅がない", "abc", 3, 0, "", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &picker{query: []rune(tt.query), pos: tt.pos}
			if got, col := p.visibleQuery(tt.limit); got != tt.want || col != tt.col {
				t.Errorf("got %q, %d; want %q, %d", got, col, tt.want, tt.col)
			}
		})
	}
}

// entriesは時刻の分からない履歴を作る。
func entries(cmds ...string) []history.Entry {
	var out []history.Entry
	for _, c := range cmds {
		out = append(out, history.Entry{Cmd: c})
	}
	return out
}

func TestAge(t *testing.T) {
	const day = 24 * 60 * 60
	for _, tt := range []struct {
		sec  int64
		want string
	}{
		{-100, "たった今"}, {59, "たった今"}, {60, "1分前"}, {3599, "59分前"}, {3600, "1時間前"},
		{day - 1, "23時間前"}, {day, "1日前"}, {30*day - 1, "29日前"}, {30 * day, "1か月前"},
		{365*day - 1, "11か月前"}, {365 * day, "1年前"}, {800 * day, "2年前"},
	} {
		if got := age(tt.sec); got != tt.want {
			t.Errorf("age(%d) = %q, want %q", tt.sec, got, tt.want)
		}
	}
}

func TestLine(t *testing.T) {
	const now = 1700000000
	p := newPicker(nil, "", now)
	plain := strings.NewReplacer("\x1b[2m", "", "\x1b[22m", "")
	tests := []struct {
		name  string
		e     history.Entry
		limit int
		want  string
	}{
		{"右端に出す", history.Entry{Cmd: "ls", Time: now - 180}, 57, "ls" + strings.Repeat(" ", 50) + "3分前"},
		{"長いコマンドは時刻の手前で切る", history.Entry{Cmd: strings.Repeat("a", 80), Time: now - 180}, 57, strings.Repeat("a", 49) + "…  3分前"},
		{"時刻が分からなければ幅を全部使う", history.Entry{Cmd: strings.Repeat("a", 57)}, 57, strings.Repeat("a", 57)},
		{"狭い画面では出さない", history.Entry{Cmd: "ls", Time: now - 180}, 56, "ls"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := plain.Replace(p.line(tt.e, nil, tt.limit)); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
