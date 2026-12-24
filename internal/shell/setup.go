package shell

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// 設定ファイルに足す行。sakkiを消した後に残ってもエラーにならないよう、あるときだけ動く形にする
const (
	zshLine  = `(( $+commands[sakki] )) && eval "$(sakki init zsh)"`
	fishLine = `type -q sakki; and sakki init fish | source`
)

// コメントではない「sakki init」の行
var configured = regexp.MustCompile(`(?m)^[^#\n]*\bsakki init\b`)

// configForは、シェルの設定ファイルの場所と、足す行を返す。
func configFor(shell string) (path, line string, err error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", "", fmt.Errorf("ホームディレクトリがわかりません: %w", err)
	}
	switch shell {
	case "zsh":
		return filepath.Join(cmp.Or(os.Getenv("ZDOTDIR"), home), ".zshrc"), zshLine, nil
	case "fish":
		dir := cmp.Or(os.Getenv("XDG_CONFIG_HOME"), filepath.Join(home, ".config"))
		return filepath.Join(dir, "fish", "config.fish"), fishLine, nil
	}
	return "", "", UnsupportedError(shell)
}

// LoginShellは、ログインシェルの名前を返す。
func LoginShell() string {
	return filepath.Base(os.Getenv("SHELL"))
}

// Setupは、確認を取ってからシェルの設定ファイルの末尾に連携の行を足す。既存の行は変えない。
func Setup(shell string, stdin io.Reader, stdout io.Writer) error {
	path, line, err := configFor(shell)
	if err != nil {
		return err
	}
	current, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("設定ファイルを読めません: %w", err)
	}
	if configured.Match(current) {
		fmt.Fprintf(stdout, "%s は設定済みです。何も変更していません。\n", path)
		return nil
	}

	fmt.Fprintf(stdout, "%s の末尾に、次の行を追加します:\n\n  %s\n\n追加しますか？ [y/N] ", path, line)
	answer, err := bufio.NewReader(stdin).ReadString('\n')
	if err != nil && err != io.EOF {
		return fmt.Errorf("入力を読めません: %w", err)
	}
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes":
	default:
		fmt.Fprintln(stdout, "何も変更していません。")
		return nil
	}

	text := "# sakki: Ctrl+R で履歴から選ぶ\n" + line + "\n"
	if len(current) > 0 {
		text = "\n" + text
		if current[len(current)-1] != '\n' {
			text = "\n" + text
		}
	}
	if err := appendFile(path, text); err != nil {
		return fmt.Errorf("設定ファイルに書き込めません: %w", err)
	}
	fmt.Fprintln(stdout, "追加しました。ターミナルを開き直すか exec "+shell+" を実行すると、Ctrl+R で使えます。")
	return nil
}

// appendFileは末尾に足すだけなので、シンボリックリンクや権限はそのまま残る。ファイルがなければ作る。
func appendFile(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(text)
	return errors.Join(err, f.Close())
}
