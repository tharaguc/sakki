package main

import (
	_ "embed"
	"fmt"
)

//go:embed init.zsh
var zshInit string

func checkShell(shell string) error {
	if shell != "zsh" {
		return fmt.Errorf("未対応のシェルです: %q（今はzshだけに対応しています）", shell)
	}
	return nil
}

func initCode(shell string) (string, error) {
	if err := checkShell(shell); err != nil {
		return "", err
	}
	return zshInit, nil
}
