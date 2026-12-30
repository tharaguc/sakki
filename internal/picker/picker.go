// Package pickerは、履歴からコマンドを選ぶ画面を端末に描く。
package picker

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/width"

	"github.com/tharaguc/sakki/internal/history"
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
	keyDeleteWord
	keyLeft
	keyRight
	keyHome
	keyEnd
	keyPageUp
	keyPageDown
	keyPasteStart // 貼り付けの始まり。終わりの印（pasteEnd）までは操作として扱わない
)

// 端末が貼り付けた文字の後ろに付ける印
const pasteEnd = "\x1b[201~"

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
	case 0x17: // Ctrl+W
		return key{kind: keyDeleteWord}, 1
	case 0x01: // Ctrl+A
		return key{kind: keyHome}, 1
	case 0x05: // Ctrl+E
		return key{kind: keyEnd}, 1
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
		case 'C':
			return key{kind: keyRight}, i + 1
		case 'D':
			return key{kind: keyLeft}, i + 1
		case 'H':
			return key{kind: keyHome}, i + 1
		case 'F':
			return key{kind: keyEnd}, i + 1
		case '~':
			switch string(b[2:i]) {
			case "1", "7":
				return key{kind: keyHome}, i + 1
			case "4", "8":
				return key{kind: keyEnd}, i + 1
			case "5":
				return key{kind: keyPageUp}, i + 1
			case "6":
				return key{kind: keyPageDown}, i + 1
			case "200":
				return key{kind: keyPasteStart}, i + 1
			}
		}
		return key{}, i + 1
	}
	return key{}, 0
}

// pickerは選択画面の状態。端末には触れない。
type picker struct {
	items   []history.Entry // 新しい順
	now     int64           // 画面を開いた時刻
	lower   []string
	query   []rune
	pos     int   // queryの中のカーソル位置
	matches []int // itemsの添字
	cursor  int   // matchesの添字
	offset  int   // 画面の一番上に出すmatchesの添字
	height  int   // 最後に描いた一覧の行数
}

// newPickerは、queryで絞り込んだ状態から始める。
func newPicker(items []history.Entry, query string, now int64) *picker {
	p := &picker{items: items, now: now, query: cleanQuery(query), lower: make([]string, len(items))}
	for i, s := range items {
		p.lower[i] = strings.ToLower(s.Cmd)
	}
	p.pos = len(p.query)
	p.filter()
	return p
}

// cleanQueryは、入力欄にあった文字を1行の絞り込みの文字に直す。
func cleanQuery(s string) []rune {
	return []rune(strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r):
			return -1
		}
		return r
	}, s))
}

func (p *picker) terms() []string {
	return strings.Fields(strings.ToLower(string(p.query)))
}

// filterは、空白で区切った語をすべて含むコマンドに絞る。大文字と小文字は区別しない。
func (p *picker) filter() {
	terms := p.terms()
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

// insertはカーソル位置に文字を入れて絞り込む。改行は空白に、ほかの制御文字は捨てる。
func (p *picker) insert(s string) {
	add := cleanQuery(s)
	p.query = slices.Insert(p.query, p.pos, add...)
	p.pos += len(add)
	p.filter()
}

// deleteBackはstartからカーソル位置までを消して絞り込む。
func (p *picker) deleteBack(start int) {
	if start == p.pos {
		return
	}
	p.query = slices.Delete(p.query, start, p.pos)
	p.pos = start
	p.filter()
}

// wordStartは、カーソルの前にある語の先頭の位置を返す。
func (p *picker) wordStart() int {
	i := p.pos
	for i > 0 && unicode.IsSpace(p.query[i-1]) {
		i--
	}
	for i > 0 && !unicode.IsSpace(p.query[i-1]) {
		i--
	}
	return i
}

// moveは選択をn件動かし、端で止める。
func (p *picker) move(n int) {
	p.cursor = max(min(p.cursor+n, len(p.matches)-1), 0)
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
		return p.items[p.matches[p.cursor]].Cmd, true, true
	case keyUp:
		p.move(-1)
	case keyDown:
		p.move(1)
	case keyPageUp:
		p.move(-max(p.height, 1))
	case keyPageDown:
		p.move(max(p.height, 1))
	case keyLeft:
		p.pos = max(p.pos-1, 0)
	case keyRight:
		p.pos = min(p.pos+1, len(p.query))
	case keyHome:
		p.pos = 0
	case keyEnd:
		p.pos = len(p.query)
	case keyRune:
		p.insert(string(k.r))
	case keyBackspace:
		p.deleteBack(max(p.pos-1, 0))
	case keyDeleteWord:
		p.deleteBack(p.wordStart())
	case keyClear:
		p.query, p.pos = nil, 0
		p.filter()
	}
	return "", false, false
}

const (
	previewMinRows = 14 // これより低い画面では全文を出さない
	previewLines   = 5
)

// renderは画面全体を描く文字列を返す。
// 上から、入力欄、件数、一覧、選択中のコマンドの全文の順に並べる。
func (p *picker) render(cols, rows int) string {
	height := max(rows-2, 1)
	preview := rows >= previewMinRows
	if preview {
		height -= previewLines + 1
	}
	p.height = height
	if p.cursor < p.offset {
		p.offset = p.cursor
	}
	if p.cursor >= p.offset+height {
		p.offset = p.cursor - height + 1
	}

	query, queryCursor := p.visibleQuery(cols - 3)

	var b strings.Builder
	b.WriteString("\x1b[H> " + query + "\x1b[K\r\n")
	status := fmt.Sprintf("  %d/%d  Enter:入力欄に入れる  Esc:閉じる", len(p.matches), len(p.items))
	b.WriteString("\x1b[2m" + truncate(status, cols-1) + "\x1b[0m\x1b[K")
	terms := p.terms()
	for i := p.offset; i < min(p.offset+height, len(p.matches)); i++ {
		line := p.line(p.items[p.matches[i]], terms, cols-3)
		b.WriteString("\r\n")
		if i == p.cursor {
			b.WriteString("\x1b[7m> " + line + "\x1b[0m\x1b[K")
		} else {
			b.WriteString("  " + line + "\x1b[K")
		}
	}
	b.WriteString("\x1b[J")
	if preview && len(p.matches) > 0 {
		fmt.Fprintf(&b, "\x1b[%d;1H\x1b[2m%s\x1b[0m", rows-previewLines, strings.Repeat("─", max(cols-1, 0)))
		cells := toCells(p.items[p.matches[p.cursor]].Cmd, terms)
		for _, line := range wrapCells(cells, cols-3, previewLines) {
			b.WriteString("\r\n  " + styled(line))
		}
	}
	fmt.Fprintf(&b, "\x1b[1;%dH", 3+queryCursor)
	return b.String()
}

// これより狭い画面では、コマンドを優先して時刻を出さない
const ageMinCols = 60

// lineは一覧の1行を、limitの幅で作る。時刻が分かるものは右端に出す。
func (p *picker) line(e history.Entry, terms []string, limit int) string {
	cells := toCells(e.Cmd, terms)
	if e.Time <= 0 || limit+3 < ageMinCols {
		return styled(truncateCells(cells, limit))
	}
	when := age(p.now - e.Time)
	room := limit - textWidth(when) - 2
	cells = truncateCells(cells, room)
	pad := strings.Repeat(" ", room-cellsWidth(cells)+2)
	return styled(cells) + pad + "\x1b[2m" + when + "\x1b[22m"
}

// ageは経過した秒数を、おおまかな表示に変える。
func age(sec int64) string {
	const minute, hour, day = 60, 60 * 60, 24 * 60 * 60
	switch {
	case sec < minute: // 時計のずれで未来になったものも含む
		return "たった今"
	case sec < hour:
		return fmt.Sprintf("%d分前", sec/minute)
	case sec < day:
		return fmt.Sprintf("%d時間前", sec/hour)
	case sec < 30*day:
		return fmt.Sprintf("%d日前", sec/day)
	case sec < 365*day:
		return fmt.Sprintf("%dか月前", min(sec/(30*day), 11))
	}
	return fmt.Sprintf("%d年前", sec/(365*day))
}

// visibleQueryは、絞り込みの文字のうちlimitの幅に収まる部分と、その中でのカーソルの桁を返す。
// 収まらないときは、カーソルが見える範囲を選ぶ。
func (p *picker) visibleQuery(limit int) (string, int) {
	start, before := p.pos, 0
	for start > 0 {
		w := runeWidth(p.query[start-1])
		if before+w > limit {
			break
		}
		before += w
		start--
	}
	end, n := p.pos, before
	for end < len(p.query) {
		w := runeWidth(p.query[end])
		if n+w > limit {
			break
		}
		n += w
		end++
	}
	return string(p.query[start:end]), before
}

// cellは画面に出す1文字。hitは絞り込みの語に一致した部分。
type cell struct {
	r   rune
	hit bool
}

const newlineMark = '↵'

// toCellsはコマンドを、一致した部分の印を付けて表示用の文字に変える。
// 履歴に含まれる制御文字が、端末への命令として働くのを防ぐ。
func toCells(s string, terms []string) []cell {
	runes := []rune(s)
	cells := make([]cell, len(runes))
	lower := make([]rune, len(runes))
	for i, r := range runes {
		lower[i] = unicode.ToLower(r)
		switch {
		case r == '\n':
			r = newlineMark
		case r == '\t':
			r = ' '
		case unicode.IsControl(r):
			r = utf8.RuneError
		}
		cells[i].r = r
	}
	for _, term := range terms {
		t := []rune(term)
		for i := 0; i+len(t) <= len(lower); i++ {
			if slices.Equal(lower[i:i+len(t)], t) {
				for k := range t {
					cells[i+k].hit = true
				}
			}
		}
	}
	return cells
}

// styledは一致した部分に色を付けた文字列を返す。
func styled(cells []cell) string {
	var b strings.Builder
	hit := false
	for _, c := range cells {
		if c.hit != hit {
			hit = c.hit
			if hit {
				b.WriteString("\x1b[1;33m")
			} else {
				b.WriteString("\x1b[22;39m")
			}
		}
		b.WriteRune(c.r)
	}
	if hit {
		b.WriteString("\x1b[22;39m")
	}
	return b.String()
}

// wrapCellsは表示幅と改行で折り返す。maxLinesに収まらなければ最後の行に「…」を付ける。
func wrapCells(cells []cell, limit, maxLines int) [][]cell {
	if limit < 2 {
		return nil
	}
	var lines [][]cell
	start, n := 0, 0
	for i, c := range cells {
		w := runeWidth(c.r)
		if n+w > limit {
			lines = append(lines, cells[start:i])
			start, n = i, 0
		}
		n += w
		if c.r == newlineMark {
			lines = append(lines, cells[start:i+1])
			start, n = i+1, 0
		}
		if len(lines) > maxLines {
			break
		}
	}
	if start < len(cells) {
		lines = append(lines, cells[start:])
	}
	if len(lines) > maxLines {
		lines = lines[:maxLines]
		last := slices.Clone(lines[maxLines-1])
		for len(last) > 0 && cellsWidth(last)+1 > limit {
			last = last[:len(last)-1]
		}
		lines[maxLines-1] = append(last, cell{r: '…'})
	}
	return lines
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

func cellsWidth(cells []cell) int {
	n := 0
	for _, c := range cells {
		n += runeWidth(c.r)
	}
	return n
}

// truncateCellsは表示幅がlimitを超える分を切り、末尾に「…」を付ける。
func truncateCells(cells []cell, limit int) []cell {
	if limit <= 0 {
		return nil
	}
	if cellsWidth(cells) <= limit {
		return cells
	}
	n := 0
	for i, c := range cells {
		w := runeWidth(c.r)
		if n+w > limit-1 {
			return append(slices.Clone(cells[:i]), cell{r: '…'})
		}
		n += w
	}
	return cells
}

func truncate(s string, limit int) string {
	return styled(truncateCells(toCells(s, nil), limit))
}
