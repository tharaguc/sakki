package history

import "strings"

// ParseFishはfishの履歴ファイルの中身を、古い順のコマンドに分ける。
// 1件は「- cmd: コマンド」の行で始まり、字下げした時刻などの行が続く。
func ParseFish(data []byte) []Entry {
	var entries []Entry
	inEntry := false // 直前の「- cmd: 」の行を1件として加えたか
	for line := range strings.SplitSeq(string(data), "\n") {
		if cmd, ok := strings.CutPrefix(line, "- cmd: "); ok {
			cmd = fishUnescaper.Replace(cmd)
			if inEntry = strings.TrimSpace(cmd) != ""; inEntry {
				entries = append(entries, Entry{Cmd: cmd})
			}
		} else if when, ok := strings.CutPrefix(line, "  when: "); ok && inEntry {
			entries[len(entries)-1].Time = parseTime(when)
		}
	}
	return entries
}

// fishは「\」を「\\」、改行を「\n」に変えて、1件を1行で保存する。
var fishUnescaper = strings.NewReplacer(`\\`, `\`, `\n`, "\n")
