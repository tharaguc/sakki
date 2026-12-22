package main

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/width"
)

type keyKind int

const (
	keyNone keyKind = iota // 無視するキー
	keyRune
	keyEnter
	keyCancel
	keyUp
	keyDown
	keyBackspace
	keyClear
)

type key struct {
	kind keyKind
	r    rune
}

// decodeKeyは入力の先頭から1キーを読み、使ったバイト数も返す。
// 続きを待つ必要があるときは0を返す。
func decodeKey(b []byte) (key, int) {
	if len(b) == 0 {
		return key{}, 0
	}
	switch b[0] {
	case '\r', '\n':
		return key{kind: keyEnter}, 1
	case 0x03, 0x07: // Ctrl+C, Ctrl+G
		return key{kind: keyCancel}, 1
	case 0x10: // Ctrl+P
		return key{kind: keyUp}, 1
	case 0x0e, 0x12: // Ctrl+N, Ctrl+R
		return key{kind: keyDown}, 1
	case 0x7f, 0x08:
		return key{kind: keyBackspace}, 1
	case 0x15: // Ctrl+U
		return key{kind: keyClear}, 1
	case 0x1b:
		return decodeEscape(b)
	}
	if !utf8.FullRune(b) {
		return key{}, 0
	}
	r, n := utf8.DecodeRune(b)
	if (r == utf8.RuneError && n == 1) || unicode.IsControl(r) {
		return key{}, n
	}
	return key{kind: keyRune, r: r}, n
}

func decodeEscape(b []byte) (key, int) {
	if len(b) == 1 {
		return key{}, 0
	}
	if b[1] != '[' && b[1] != 'O' {
		return key{}, 2 // Alt+キー
	}
	for i := 2; i < len(b); i++ {
		if b[i] < 0x40 || b[i] > 0x7e {
			continue
		}
		switch b[i] {
		case 'A':
			return key{kind: keyUp}, i + 1
		case 'B':
			return key{kind: keyDown}, i + 1
		}
		return key{}, i + 1
	}
	return key{}, 0
}

// pickerは選択画面の状態。端末には触れない。
type picker struct {
	items   []string // 新しい順
	lower   []string
	query   []rune
	matches []int // itemsの添字
	cursor  int   // matchesの添字
	offset  int   // 画面の一番上に出すmatchesの添字
}

func newPicker(items []string) *picker {
	p := &picker{items: items, lower: make([]string, len(items))}
	for i, s := range items {
		p.lower[i] = strings.ToLower(s)
	}
	p.filter()
	return p
}

// filterは、空白で区切った語をすべて含むコマンドに絞る。大文字と小文字は区別しない。
func (p *picker) filter() {
	terms := strings.Fields(strings.ToLower(string(p.query)))
	p.matches = p.matches[:0]
	p.cursor, p.offset = 0, 0
next:
	for i, s := range p.lower {
		for _, t := range terms {
			if !strings.Contains(s, t) {
				continue next
			}
		}
		p.matches = append(p.matches, i)
	}
}

// handleはキーを1つ処理する。doneがtrueなら画面を閉じ、okがtrueならselectedが選ばれている。
func (p *picker) handle(k key) (selected string, ok, done bool) {
	switch k.kind {
	case keyCancel:
		return "", false, true
	case keyEnter:
		if len(p.matches) == 0 {
			return "", false, false
		}
		return p.items[p.matches[p.cursor]], true, true
	case keyUp:
		p.cursor = max(p.cursor-1, 0)
	case keyDown:
		p.cursor = max(min(p.cursor+1, len(p.matches)-1), 0)
	case keyRune:
		p.query = append(p.query, k.r)
		p.filter()
	case keyBackspace:
		if len(p.query) > 0 {
			p.query = p.query[:len(p.query)-1]
			p.filter()
		}
	case keyClear:
		p.query = nil
		p.filter()
	}
	return "", false, false
}

// renderは画面全体を描く文字列を返す。
func (p *picker) render(cols, rows int) string {
	height := max(rows-2, 1)
	if p.cursor < p.offset {
		p.offset = p.cursor
	}
	if p.cursor >= p.offset+height {
		p.offset = p.cursor - height + 1
	}

	// 入力が長いときは末尾を見せる
	query := p.query
	for len(query) > 0 && textWidth(string(query)) > cols-3 {
		query = query[1:]
	}

	var b strings.Builder
	b.WriteString("\x1b[H> " + string(query) + "\x1b[K\r\n")
	status := fmt.Sprintf("  %d/%d  Enter:入力欄に入れる  Esc:閉じる", len(p.matches), len(p.items))
	b.WriteString("\x1b[2m" + truncate(status, cols-1) + "\x1b[0m\x1b[K")
	for i := p.offset; i < min(p.offset+height, len(p.matches)); i++ {
		line := truncate(displayLine(p.items[p.matches[i]]), cols-3)
		b.WriteString("\r\n")
		if i == p.cursor {
			b.WriteString("\x1b[7m> " + line + "\x1b[0m\x1b[K")
		} else {
			b.WriteString("  " + line + "\x1b[K")
		}
	}
	fmt.Fprintf(&b, "\x1b[J\x1b[1;%dH", 3+textWidth(string(query)))
	return b.String()
}

// displayLineはコマンドを1行で安全に表示できる形にする。
// 履歴に含まれる制御文字が、端末への命令として働くのを防ぐ。
func displayLine(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n':
			return '↵'
		case r == '\t':
			return ' '
		case unicode.IsControl(r):
			return utf8.RuneError
		}
		return r
	}, s)
}

func runeWidth(r rune) int {
	if unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf) {
		return 0
	}
	switch width.LookupRune(r).Kind() {
	case width.EastAsianWide, width.EastAsianFullwidth:
		return 2
	}
	return 1
}

func textWidth(s string) int {
	n := 0
	for _, r := range s {
		n += runeWidth(r)
	}
	return n
}

// truncateは表示幅がlimitを超える文字列を切り、末尾に「…」を付ける。
func truncate(s string, limit int) string {
	if limit <= 0 {
		return ""
	}
	if textWidth(s) <= limit {
		return s
	}
	n := 0
	for i, r := range s {
		w := runeWidth(r)
		if n+w > limit-1 {
			return s[:i] + "…"
		}
		n += w
	}
	return s
}
