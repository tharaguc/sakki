package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// sakkiを消した後に残ってもエラーにならないよう、あるときだけ動く形にする
const zshrcLine = `(( $+commands[sakki] )) && eval "$(sakki init zsh)"`

// コメントではない「sakki init」の行
var zshrcConfigured = regexp.MustCompile(`(?m)^[^#\n]*\bsakki init\b`)

func zshrcPath() (string, error) {
	if dir := os.Getenv("ZDOTDIR"); dir != "" {
		return filepath.Join(dir, ".zshrc"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("ホームディレクトリがわかりません: %w", err)
	}
	return filepath.Join(home, ".zshrc"), nil
}

// runSetupは、確認を取ってから.zshrcの末尾に連携コードの行を足す。既存の行は変えない。
func runSetup(stdin io.Reader, stdout io.Writer) error {
	path, err := zshrcPath()
	if err != nil {
		return err
	}
	current, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("設定ファイルを読めません: %w", err)
	}
	if zshrcConfigured.Match(current) {
		fmt.Fprintf(stdout, "%s は設定済みです。何も変更していません。\n", path)
		return nil
	}

	fmt.Fprintf(stdout, "%s の末尾に、次の行を追加します:\n\n  %s\n\n追加しますか？ [y/N] ", path, zshrcLine)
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

	text := "# sakki: Ctrl+R で履歴から選ぶ\n" + zshrcLine + "\n"
	if len(current) > 0 {
		text = "\n" + text
		if current[len(current)-1] != '\n' {
			text = "\n" + text
		}
	}
	if err := appendFile(path, text); err != nil {
		return fmt.Errorf("設定ファイルに書き込めません: %w", err)
	}
	fmt.Fprintln(stdout, "追加しました。ターミナルを開き直すか exec zsh を実行すると、Ctrl+R で使えます。")
	return nil
}

// appendFileは末尾に足すだけなので、シンボリックリンクや権限はそのまま残る。
func appendFile(path, text string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(text)
	return errors.Join(err, f.Close())
}
