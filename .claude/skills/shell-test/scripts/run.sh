#!/usr/bin/env bash
# sakkiのシェル連携を、隔離した環境のtmuxで確かめる。
# 使い方: run.sh <sakkiのバイナリ> [zsh] [bash] [fish]
# macOS標準のbash 3.2でも動くように書いている。
set -u

if [ $# -lt 1 ] || [ ! -x "$1" ] || [ -d "$1" ]; then
  echo "使い方: run.sh <sakkiのバイナリ> [zsh] [bash] [fish]" >&2
  exit 2
fi
command -v tmux >/dev/null || { echo "tmuxが必要です" >&2; exit 2; }

BIN="$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"
shift
[ $# -gt 0 ] || set -- zsh bash fish

SOCK="sakki-test-$$"
ROOT="$(mktemp -d "${TMPDIR:-/tmp}/sakki-test.XXXXXX")" || exit 2
TARGET="touch sakki_target_ran"
ran=0
failed=0

tm() { tmux -L "$SOCK" -f /dev/null "$@"; }
cleanup() {
  tm kill-server 2>/dev/null
  # シェルが終了時に履歴を書くことがあるので、消えるまで少し待つ
  local i=0
  while [ $i -lt 20 ]; do
    rm -rf "$ROOT" 2>/dev/null
    sleep 0.1
    [ -e "$ROOT" ] || return 0
    i=$((i + 1))
  done
}
trap cleanup EXIT
trap 'exit 130' INT TERM

screen() { tm capture-pane -p -t "$SESSION" 2>/dev/null; }
last_line() { screen | sed 's/[[:space:]]*$//' | grep -v '^$' | tail -n 1; }

# 条件が成り立つまで最大5秒待つ
wait_until() {
  local i=0
  while [ $i -lt 50 ]; do
    "$@" && return 0
    sleep 0.1
    i=$((i + 1))
  done
  return 1
}
shows() { screen | grep -qF -- "$1"; }
hides() { ! shows "$1"; }
line_is() { [ "$(last_line)" = "$1" ]; }

pass() { echo "PASS  $SH  $1"; }
fail() {
  echo "FAIL  $SH  $1: $2"
  echo "----- 画面 -----"
  screen | sed 's/[[:space:]]*$//' | grep -v '^$'
  echo "----------------"
  failed=1
}

# 架空の履歴と設定だけを持つHOMEを作り、シェルを起動する
start() {
  SESSION="$SH-$1"
  H="$ROOT/$SESSION"
  mkdir -p "$H/bin" "$H/.config/fish" "$H/.local/share/fish"
  ln -s "$BIN" "$H/bin/sakki"
  case "$SH" in
    zsh)
      printf ': 1700000001:0;echo decoy_one\n: 1700000002:0;%s\n: 1700000003:0;echo decoy_two\n' "$TARGET" >"$H/.zsh_history"
      cat >"$H/.zshrc" <<'RC'
HISTFILE=$HOME/.zsh_history
HISTSIZE=1000
SAVEHIST=1000
PROMPT='READY> '
eval "$(sakki init zsh)"
RC
      CMD="zsh -d -i"
      ;;
    bash)
      printf 'echo decoy_one\n%s\necho decoy_two\n' "$TARGET" >"$H/.bash_history"
      cat >"$H/.bashrc" <<'RC'
HISTFILE=$HOME/.bash_history
PS1='READY> '
eval "$(sakki init bash)"
RC
      CMD="bash --noprofile --rcfile $H/.bashrc -i"
      ;;
    fish)
      printf -- '- cmd: echo decoy_one\n  when: 1700000001\n- cmd: %s\n  when: 1700000002\n- cmd: echo decoy_two\n  when: 1700000003\n' "$TARGET" >"$H/.local/share/fish/fish_history"
      cat >"$H/.config/fish/config.fish" <<'RC'
set -g fish_greeting
set -g fish_autosuggestion_enabled 0
function fish_prompt; echo -n 'READY> '; end
function fish_right_prompt; end
# fish標準のCtrl+R検索を無効にする（sakkiが動かなくても合格するのを防ぐ）
bind \cr true
sakki init fish | source
RC
      CMD="fish -i"
      ;;
  esac
  tm new-session -d -s "$SESSION" -x 100 -y 30 -c "$H" \
    "env -u ZDOTDIR -u HISTFILE -u BASH_ENV HOME='$H' XDG_CONFIG_HOME='$H/.config' XDG_DATA_HOME='$H/.local/share' PATH='$H/bin:$PATH' $CMD"
  wait_until line_is "READY>"
}

test_pick() {
  start pick || { fail pick "プロンプトが出ない"; return; }
  tm send-keys -t "$SESSION" C-r
  wait_until shows decoy_one || { fail pick "Ctrl+Rで一覧が開かない"; return; }
  tm send-keys -t "$SESSION" -l target
  wait_until hides decoy_one || { fail pick "絞り込めない"; return; }
  tm send-keys -t "$SESSION" Enter
  if ! wait_until line_is "READY> $TARGET"; then
    if [ -e "$H/sakki_target_ran" ]; then
      fail no-autorun "選んだだけでコマンドが実行された"
    else
      fail pick "選んだコマンドが入力欄に入らない"
    fi
    return
  fi
  pass pick
  sleep 0.5
  if [ -e "$H/sakki_target_ran" ]; then
    fail no-autorun "選んだだけでコマンドが実行された"
    return
  fi
  pass no-autorun
  tm send-keys -t "$SESSION" Enter
  wait_until test -e "$H/sakki_target_ran" || { fail run "Enterで実行されない"; return; }
  pass run
}

test_query() {
  start query || { fail query "プロンプトが出ない"; return; }
  tm send-keys -t "$SESSION" -l target
  wait_until line_is "READY> target" || { fail query "文字を入力できない"; return; }
  tm send-keys -t "$SESSION" C-r
  wait_until shows "$TARGET" || { fail query "一致するコマンドが出ない"; return; }
  hides decoy_one || { fail query "入力途中の文字で絞り込まれていない"; return; }
  tm send-keys -t "$SESSION" Enter
  wait_until line_is "READY> $TARGET" || { fail query "選んだコマンドに置き換わらない"; return; }
  pass query
}

test_cancel() {
  start cancel || { fail cancel "プロンプトが出ない"; return; }
  tm send-keys -t "$SESSION" -l echo
  wait_until line_is "READY> echo" || { fail cancel "文字を入力できない"; return; }
  tm send-keys -t "$SESSION" C-r
  wait_until shows decoy_one || { fail cancel "Ctrl+Rで一覧が開かない"; return; }
  tm send-keys -t "$SESSION" Escape
  wait_until hides decoy_one || { fail cancel "Escで閉じない"; return; }
  wait_until line_is "READY> echo" || { fail cancel "入力途中の文字が残っていない"; return; }
  pass cancel
}

# 改行を含む長い文字を選択画面に貼り付けても、選択も実行もされない。
# 一度に読み切れない長さにして、残りがシェルに流れないことも確かめる。
test_paste() {
  start paste || { fail paste "プロンプトが出ない"; return; }
  tm send-keys -t "$SESSION" C-r
  wait_until shows decoy_one || { fail paste "Ctrl+Rで一覧が開かない"; return; }
  {
    echo target
    local i=0
    while [ $i -lt 200 ]; do
      echo ": filler $i"
      i=$((i + 1))
    done
    echo "touch sakki_paste_ran"
  } >"$H/paste.txt"
  tm load-buffer "$H/paste.txt"
  tm paste-buffer -p -t "$SESSION"
  wait_until hides decoy_one || { fail paste "貼り付けた文字で絞り込まれない"; return; }
  sleep 1
  if [ -e "$H/sakki_paste_ran" ] || [ -e "$H/sakki_target_ran" ]; then
    fail paste "貼り付けただけでコマンドが実行された"
    return
  fi
  shows "Esc:" || { fail paste "貼り付けただけで選択画面が閉じた"; return; }
  tm send-keys -t "$SESSION" Escape
  wait_until line_is "READY>" || { fail paste "閉じたあとに貼り付けた文字が残っている"; return; }
  pass paste
}

for SH in "$@"; do
  case "$SH" in
    zsh | bash | fish) ;;
    *) echo "未対応のシェル: $SH" >&2; exit 2 ;;
  esac
  command -v "$SH" >/dev/null || { echo "SKIP  $SH  インストールされていない"; continue; }
  if [ "$SH" = bash ] && [ "$(bash -c 'echo "${BASH_VERSINFO[0]}"')" -lt 4 ]; then
    echo "SKIP  bash  4以上が必要（macOSなら brew install bash）"
    continue
  fi
  ran=1
  test_pick
  test_query
  test_cancel
  test_paste
done

[ $ran -eq 1 ] || { echo "1つも実行できませんでした" >&2; exit 1; }
exit $failed
