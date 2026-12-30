// sakkiは、シェルの履歴から「さっきのコマンド」を呼び出すCLI。
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/tharaguc/sakki/internal/history"
	"github.com/tharaguc/sakki/internal/picker"
	"github.com/tharaguc/sakki/internal/shell"
)

// versionはリリースビルドで -ldflags "-X main.version=..." により埋め込む。
var version = "dev"

const usage = `使い方:
  sakki setup [zsh|fish]                  確認のうえ、シェルの設定ファイルに連携を追加する
                                          （省略時はログインシェル）
  sakki init zsh|fish                     連携コードを標準出力に出す
  sakki pick --shell zsh|fish --histfile PATH [--session|--session-times]
                                          選択画面を開く（連携コードから呼ばれる）
                                          --session: 今のシェルの履歴を標準入力から
                                          NUL区切り・古い順で受け取る
                                          --session-times: 同じ。各件の先頭に
                                          「時刻（UNIX時間の秒）;」を付ける
                                          環境変数SAKKI_QUERY: 最初の絞り込みの文字
  sakki --version                         バージョンを表示する

自分で設定する場合は、次の行を書く:
  ~/.zshrc                    eval "$(sakki init zsh)"
  ~/.config/fish/config.fish  sakki init fish | source
`

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "sakki:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New("サブコマンドが必要です\n" + usage)
	}
	switch args[0] {
	case "init":
		if len(args) != 2 {
			return errors.New("シェルを1つ指定してください（例: sakki init zsh）")
		}
		code, err := shell.InitCode(args[1])
		if err != nil {
			return err
		}
		_, err = io.WriteString(stdout, code)
		return err
	case "setup":
		switch len(args) {
		case 1:
			name := shell.LoginShell()
			if _, err := shell.InitCode(name); err != nil {
				return fmt.Errorf("%w\n使うシェルを指定してください（例: sakki setup zsh）", err)
			}
			return shell.Setup(name, stdin, stdout)
		case 2:
			return shell.Setup(args[1], stdin, stdout)
		}
		return errors.New("シェルは1つだけ指定できます（例: sakki setup zsh）")
	case "pick":
		return runPick(args[1:], stdin, stdout)
	case "version", "-v", "--version":
		_, err := fmt.Fprintln(stdout, "sakki", version)
		return err
	case "help", "-h", "--help":
		_, err := io.WriteString(stdout, usage)
		return err
	default:
		return fmt.Errorf("不明なサブコマンドです: %s", args[0])
	}
}

// queryEnvは、入力途中の文字を連携コードから受け取る環境変数。
// 秘密情報が含まれていてもpsで他の利用者に見えないよう、引数にはしない。
const queryEnv = "SAKKI_QUERY"

// runPickは選ばれたコマンドだけをstdoutに出す。キャンセル時は何も出さない。
func runPick(args []string, stdin io.Reader, stdout io.Writer) error {
	fs := flag.NewFlagSet("pick", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	shellName := fs.String("shell", "", "")
	histfile := fs.String("histfile", "", "")
	useSession := fs.Bool("session", false, "") // v0.4.0までの連携コードが使う
	useTimes := fs.Bool("session-times", false, "")
	if err := fs.Parse(args); err != nil {
		return err
	}
	var parse func([]byte) []history.Entry
	switch *shellName {
	case "zsh":
		parse = history.ParseZsh
	case "fish":
		parse = history.ParseFish
	default:
		return shell.UnsupportedError(*shellName)
	}
	var session []history.Entry
	if *useSession || *useTimes {
		data, err := io.ReadAll(stdin)
		if err != nil {
			return fmt.Errorf("今のシェルの履歴を受け取れません: %w", err)
		}
		session = history.ParseSession(data, *useTimes)
	}
	saved, err := readHistfile(*histfile, parse)
	// 新しいシェルなどでファイルがなくても、今のシェルの分があれば開く
	if err != nil && len(session) == 0 {
		return err
	}
	// 今のシェルで打った分を、ファイルの履歴より新しいものとして扱う
	selected, ok, err := picker.Pick(history.LatestUnique(append(saved, session...)), os.Getenv(queryEnv))
	if err != nil || !ok {
		return err
	}
	_, err = io.WriteString(stdout, selected)
	return err
}

func readHistfile(path string, parse func([]byte) []history.Entry) ([]history.Entry, error) {
	if path == "" {
		return nil, errors.New("履歴ファイルが指定されていません（履歴を保存しない設定になっていないか確認してください）")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("履歴ファイルを読めません: %w", err)
	}
	return parse(data), nil
}
