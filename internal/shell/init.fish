# sakki: fish連携
if status is-interactive
    function _sakki_widget
        # 履歴ファイルの場所は、fishの決まりに合わせる。
        # プライベートモードでは過去の履歴を見せないので、場所を渡さない。
        set -l name fish
        set -q fish_history; and set name $fish_history
        test "$name" = default; and set name fish
        set -l dir ~/.local/share
        test -n "$XDG_DATA_HOME"; and set dir $XDG_DATA_HOME
        set -l histfile
        if test -n "$name"; and not set -q fish_private_mode
            set histfile $dir/fish/{$name}_history
        end

        # 入力途中の文字は、最初の絞り込みに使う。
        # sakkiは成功時に標準エラーへ何も出さないので、失敗時の理由をまとめて受け取れる。
        set -lx SAKKI_QUERY (commandline | string collect)
        set -l out (command sakki pick --shell=fish --histfile="$histfile" 2>&1 | string collect)
        set -l code $pipestatus[1]
        if test $code -ne 0
            printf '\n%s\n' "$out"
        else if test -n "$out"
            # 入力欄に入れるだけで、実行はしない。空ならキャンセルなので何も変えない。
            commandline -r -- $out
        end
        commandline -f repaint
    end
    bind \cr _sakki_widget
    bind -M insert \cr _sakki_widget
end
