# sakki: zsh連携
if [[ -o zle ]]; then
  _sakki_widget() {
    emulate -L zsh
    local out line
    local -a words session
    # zshは標準では終了時に履歴を書き出すので、このシェルで打った分はメモリから取り出して渡す。
    # fcの表示では改行が「\n」に変わるため、番号と時刻だけを使い、中身は$historyから取る。
    zmodload zsh/parameter
    for line in ${(f)"$(builtin fc -lI -t '%s' 1 2>/dev/null)"}; do
      words=(${=line})
      session+=("${words[2]};${history[${words[1]}]}")
    done
    # 入力途中の文字は、最初の絞り込みに使う。
    # HISTFILEは通常exportされないので、ここで渡す。
    # sakkiは成功時に標準エラーへ何も出さないので、失敗時の理由をまとめて受け取れる。
    if out="$(builtin print -rN -- "${session[@]}" |
      SAKKI_QUERY="$BUFFER" command sakki pick --shell=zsh --histfile="${HISTFILE-}" --session-times 2>&1)"; then
      # 入力欄に入れるだけで、実行はしない。空ならキャンセルなので何も変えない。
      if [[ -n "$out" ]]; then
        BUFFER="$out"
        CURSOR=${#BUFFER}
      fi
      zle reset-prompt
    else
      zle reset-prompt
      zle -M -- "$out"
    fi
    # sakkiは貼り付けの印（bracketed paste）を有効にしたまま終わる。zshで使わない設定なら無効に戻す。
    (( ${+zle_bracketed_paste} )) || builtin print -n '\e[?2004l' >/dev/tty
  }
  zle -N _sakki_widget
  bindkey -M emacs '^R' _sakki_widget
  bindkey -M viins '^R' _sakki_widget
  bindkey -M vicmd '^R' _sakki_widget
fi
