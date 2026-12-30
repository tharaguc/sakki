// Package historyは、シェルの履歴を解析する。
package history

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"
)

// Entryは履歴の1件。
type Entry struct {
	Cmd  string
	Time int64 // 実行した時刻（UNIX時間の秒）。分からなければ0
}

// zshのEXTENDED_HISTORY形式の先頭部分（": 時刻:秒数;"）
var zshExtendedPrefix = regexp.MustCompile(`^: *(\d+):\d+;`)

// ParseZshはzshの履歴ファイルの中身を、古い順のコマンドに分ける。
func ParseZsh(data []byte) []Entry {
	var entries []Entry
	var entry []byte
	add := func() {
		cmd, when := entry, int64(0)
		if m := zshExtendedPrefix.FindSubmatch(entry); m != nil {
			cmd, when = entry[len(m[0]):], parseTime(string(m[1]))
		}
		// 末尾が「\」のコマンドは、次の行とつながらないようzshが空白を1つ足して保存する
		if t := bytes.TrimRight(cmd, " "); len(t) < len(cmd) && bytes.HasSuffix(t, []byte(`\`)) {
			cmd = cmd[:len(cmd)-1]
		}
		if s := string(unmetafy(cmd)); strings.TrimSpace(s) != "" {
			entries = append(entries, Entry{s, when})
		}
		entry = nil
	}
	for len(data) > 0 {
		line, rest, hasNewline := bytes.Cut(data, []byte("\n"))
		data = rest
		// コマンド中の改行は「\」+改行で保存される
		if hasNewline && bytes.HasSuffix(line, []byte(`\`)) {
			entry = append(entry, line[:len(line)-1]...)
			entry = append(entry, '\n')
			continue
		}
		entry = append(entry, line...)
		add()
	}
	if len(entry) > 0 {
		add()
	}
	return entries
}

// ParseSessionは、連携コードから渡されたNUL区切りの履歴を分ける。
// timedなら、各件の先頭に「時刻;」が付いている。
func ParseSession(data []byte, timed bool) []Entry {
	var entries []Entry
	for s := range strings.SplitSeq(string(data), "\x00") {
		var when int64
		if timed {
			t, cmd, _ := strings.Cut(s, ";")
			s, when = cmd, parseTime(t)
		}
		if strings.TrimSpace(s) != "" {
			entries = append(entries, Entry{s, when})
		}
	}
	return entries
}

// parseTimeは、読めない時刻を「分からない」を表す0にする。
func parseTime(s string) int64 {
	t, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0
	}
	return t
}

// unmetafyはzsh独自の変換を元に戻す。
// zshは一部のバイトを、0x83と「元の値 XOR 0x20」の2バイトにして保存する。
func unmetafy(b []byte) []byte {
	const meta = 0x83
	out := make([]byte, 0, len(b))
	for i := 0; i < len(b); i++ {
		if b[i] == meta && i+1 < len(b) {
			i++
			out = append(out, b[i]^0x20)
			continue
		}
		out = append(out, b[i])
	}
	return out
}

// LatestUniqueは古い順の履歴を新しい順に並べ、同じコマンドは最新の1件だけ残す。
func LatestUnique(entries []Entry) []Entry {
	seen := make(map[string]bool, len(entries))
	out := make([]Entry, 0, len(entries))
	for i := len(entries) - 1; i >= 0; i-- {
		if e := entries[i]; !seen[e.Cmd] {
			seen[e.Cmd] = true
			out = append(out, e)
		}
	}
	return out
}
