package history

import (
	"slices"
	"testing"
)

func TestParseFish(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"空", "", nil},
		{"複数件", "- cmd: echo one\n  when: 1700000001\n- cmd: echo two\n  when: 1700000002\n", []string{"echo one", "echo two"}},
		{"パス付き", "- cmd: cat demo.txt\n  when: 1700000001\n  paths:\n    - demo.txt\n- cmd: ls\n  when: 1700000002\n", []string{"cat demo.txt", "ls"}},
		{"複数行", `- cmd: for i in 1\necho $i\nend` + "\n  when: 1700000001\n", []string{"for i in 1\necho $i\nend"}},
		{"\\の直後のnは改行ではない", `- cmd: echo 'a\\n b\\\\c'` + "\n", []string{`echo 'a\n b\\c'`}},
		{"\\で行を継続", `- cmd: echo a \\\n  b` + "\n", []string{"echo a \\\n  b"}},
		{"日本語", "- cmd: echo テスト\n", []string{"echo テスト"}},
		{"コロンや引用符を含む", "- cmd: echo \"a: b\" # c\n", []string{`echo "a: b" # c`}},
		{"末尾の改行なし", "- cmd: echo one", []string{"echo one"}},
		{"空のコマンドは無視", "- cmd: \n  when: 1700000001\n", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cmds(ParseFish([]byte(tt.in))); !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
