package history

import (
	"strings"
)

// ParseFishはfishの履歴ファイルの中身を、古い順のコマンドに分ける。
// 1件は「- cmd: コマンド」の行で始まり、字下げした時刻などの行が続く。
func ParseFish(data []byte) []string {
	var cmds []string
	for line := range strings.SplitSeq(string(data), "\n") {
		cmd, ok := strings.CutPrefix(line, "- cmd: ")
		if !ok {
			continue
		}
		if cmd = fishUnescaper.Replace(cmd); strings.TrimSpace(cmd) != "" {
			cmds = append(cmds, cmd)
		}
	}
	return cmds
}

// fishは「\」を「\\」、改行を「\n」に変えて、1件を1行で保存する。
var fishUnescaper = strings.NewReplacer(`\\`, `\`, `\n`, "\n")
