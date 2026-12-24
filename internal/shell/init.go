// Package shellは、シェルとの連携コードと、その設定を扱う。
package shell

import (
	_ "embed"
	"fmt"
)

//go:embed init.zsh
var zshInit string

//go:embed init.fish
var fishInit string

// InitCodeは、シェルの設定から読み込む連携コードを返す。
func InitCode(shell string) (string, error) {
	switch shell {
	case "zsh":
		return zshInit, nil
	case "fish":
		return fishInit, nil
	}
	return "", UnsupportedError(shell)
}

// UnsupportedErrorは、対応していないシェルを指定されたときのエラーを返す。
func UnsupportedError(shell string) error {
	return fmt.Errorf("未対応のシェルです: %q（zshとfishに対応しています）", shell)
}
