// Package historyは、シェルの履歴を解析する。
package history

import (
	"bytes"
	"regexp"
	"strings"
)

// zshのEXTENDED_HISTORY形式の先頭部分（": 時刻:秒数;"）
var zshExtendedPrefix = regexp.MustCompile(`^: *\d+:\d+;`)

// parseZshHistoryはzshの履歴ファイルの中身を、古い順のコマンドに分ける。
func ParseZsh(data []byte) []string {
	var cmds []string
	var entry []byte
	add := func() {
		cmd := entry[len(zshExtendedPrefix.Find(entry)):]
		// 末尾が「\」のコマンドは、次の行とつながらないようzshが空白を1つ足して保存する
		if t := bytes.TrimRight(cmd, " "); len(t) < len(cmd) && bytes.HasSuffix(t, []byte(`\`)) {
			cmd = cmd[:len(cmd)-1]
		}
		if s := string(unmetafy(cmd)); strings.TrimSpace(s) != "" {
			cmds = append(cmds, s)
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
	return cmds
}

// parseSessionは、連携コードから渡されたNUL区切りの履歴を分ける。
func ParseSession(data []byte) []string {
	var cmds []string
	for s := range strings.SplitSeq(string(data), "\x00") {
		if strings.TrimSpace(s) != "" {
			cmds = append(cmds, s)
		}
	}
	return cmds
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

// latestUniqueは古い順のコマンドを新しい順に並べ、同じものは最新の1件だけ残す。
func LatestUnique(cmds []string) []string {
	seen := make(map[string]bool, len(cmds))
	out := make([]string, 0, len(cmds))
	for i := len(cmds) - 1; i >= 0; i-- {
		if !seen[cmds[i]] {
			seen[cmds[i]] = true
			out = append(out, cmds[i])
		}
	}
	return out
}
