// Package shellは、シェルとの連携コードと、その設定を扱う。
package shell

import (
	_ "embed"
	"fmt"
)

//go:embed init.zsh
var zshInit string

// Checkは、対応しているシェルかどうかを確かめる。
func Check(shell string) error {
	if shell != "zsh" {
		return fmt.Errorf("未対応のシェルです: %q（今はzshだけに対応しています）", shell)
	}
	return nil
}

// InitCodeは、シェルの設定から読み込む連携コードを返す。
func InitCode(shell string) (string, error) {
	if err := Check(shell); err != nil {
		return "", err
	}
	return zshInit, nil
}
