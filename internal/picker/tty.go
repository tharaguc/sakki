package picker

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/term"
)

// Escキーと、Escで始まる矢印キーなどを区別するために待つ時間
const escapeTimeout = 50 * time.Millisecond

// Pickはqueryで絞り込んだ選択画面を/dev/ttyに開く。キャンセルされたらokはfalse。
func Pick(items []string, query string) (selected string, ok bool, err error) {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return "", false, fmt.Errorf("端末を開けません: %w", err)
	}
	defer tty.Close()
	fd := int(tty.Fd())
	state, err := term.MakeRaw(fd)
	if err != nil {
		return "", false, fmt.Errorf("端末を設定できません: %w", err)
	}
	defer term.Restore(fd, state)

	// 別画面に切り替え、終わったら元の画面とカーソル位置に戻す
	io.WriteString(tty, "\x1b[?1049h\x1b[?7l")
	defer io.WriteString(tty, "\x1b[?7h\x1b[?1049l")

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT)
	defer signal.Stop(stop)
	resize := make(chan os.Signal, 1)
	signal.Notify(resize, syscall.SIGWINCH)
	defer signal.Stop(resize)

	input := make(chan []byte)
	go func() {
		defer close(input)
		for {
			buf := make([]byte, 256)
			n, err := tty.Read(buf)
			if n > 0 {
				input <- buf[:n]
			}
			if err != nil {
				return
			}
		}
	}()

	p := newPicker(items, query)
	var pending []byte
	for {
		cols, rows, err := term.GetSize(fd)
		if err != nil || cols <= 0 || rows <= 0 {
			cols, rows = 80, 24
		}
		if _, err := io.WriteString(tty, p.render(cols, rows)); err != nil {
			return "", false, fmt.Errorf("端末に書けません: %w", err)
		}

		var timeout <-chan time.Time
		if len(pending) > 0 {
			timeout = time.After(escapeTimeout)
		}
		select {
		case <-stop:
			return "", false, nil
		case <-resize:
		case <-timeout:
			// 続きが来なかった。Esc単独ならキャンセル、それ以外の半端な入力は捨てる
			if len(pending) == 1 && pending[0] == 0x1b {
				return "", false, nil
			}
			pending = nil
		case b, open := <-input:
			if !open {
				return "", false, nil
			}
			pending = append(pending, b...)
			for {
				k, n := decodeKey(pending)
				if n == 0 {
					break
				}
				pending = pending[n:]
				if selected, ok, done := p.handle(k); done {
					return selected, ok, nil
				}
			}
		}
	}
}
