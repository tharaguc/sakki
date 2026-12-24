package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const addedBlock = "# sakki: Ctrl+R で履歴から選ぶ\n" + zshLine + "\n"

func setupHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ZDOTDIR", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	return home
}

func TestSetup(t *testing.T) {
	tests := []struct {
		name   string
		before string
		answer string
		want   string
	}{
		{"末尾に足す", "alias a=b\n", "y\n", "alias a=b\n\n" + addedBlock},
		{"末尾に改行がない", "alias a=b", "yes\n", "alias a=b\n\n" + addedBlock},
		{"空のファイル", "", "Y\n", addedBlock},
		{"断る", "alias a=b\n", "n\n", "alias a=b\n"},
		{"Enterだけなら足さない", "alias a=b\n", "\n", "alias a=b\n"},
		{"入力がなければ足さない", "alias a=b\n", "", "alias a=b\n"},
		{"READMEの行で設定済み", "eval \"$(sakki init zsh)\"\n", "y\n", "eval \"$(sakki init zsh)\"\n"},
		{"setupで設定済み", addedBlock, "y\n", addedBlock},
		{"コメントは設定済みとみなさない", "# eval \"$(sakki init zsh)\"\n", "y\n", "# eval \"$(sakki init zsh)\"\n\n" + addedBlock},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(setupHome(t), ".zshrc")
			if err := os.WriteFile(path, []byte(tt.before), 0o600); err != nil {
				t.Fatal(err)
			}
			var out strings.Builder
			if err := Setup("zsh", strings.NewReader(tt.answer), &out); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			if !strings.Contains(out.String(), path) {
				t.Errorf("書き込み先を表示していない: %q", out.String())
			}
			if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
				t.Errorf("権限が変わった: %v", info.Mode())
			}
		})
	}
}

func TestSetupCreatesFileInZdotdir(t *testing.T) {
	home, dir := setupHome(t), t.TempDir()
	t.Setenv("ZDOTDIR", dir)
	if err := Setup("zsh", strings.NewReader("y\n"), &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, ".zshrc")); err != nil || string(got) != addedBlock {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := os.Lstat(filepath.Join(home, ".zshrc")); !os.IsNotExist(err) {
		t.Errorf("HOMEにも作られた: %v", err)
	}
}

func TestSetupKeepsSymlink(t *testing.T) {
	home := setupHome(t)
	target := filepath.Join(t.TempDir(), "zshrc")
	link := filepath.Join(home, ".zshrc")
	if err := os.WriteFile(target, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := Setup("zsh", strings.NewReader("y\n"), &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("リンクが置き換わった: %v, %v", info, err)
	}
	if got, _ := os.ReadFile(target); string(got) != addedBlock {
		t.Errorf("got %q", got)
	}
}

func TestSetupFish(t *testing.T) {
	home := setupHome(t)
	path := filepath.Join(home, ".config", "fish", "config.fish")
	want := "# sakki: Ctrl+R で履歴から選ぶ\n" + fishLine + "\n"
	for range 2 { // 2回目は設定済みなので変わらない
		if err := Setup("fish", strings.NewReader("y\n"), &strings.Builder{}); err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile(path); err != nil || string(got) != want {
			t.Errorf("got %q, %v; want %q", got, err, want)
		}
	}
	if _, err := os.Lstat(filepath.Join(home, ".zshrc")); !os.IsNotExist(err) {
		t.Errorf(".zshrcにも書いた: %v", err)
	}
}

func TestSetupUnsupported(t *testing.T) {
	setupHome(t)
	if err := Setup("bash", strings.NewReader("y\n"), &strings.Builder{}); err == nil {
		t.Error("エラーにならない")
	}
}
