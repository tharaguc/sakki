package picker

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/term"

	"github.com/tharaguc/sakki/internal/history"
)

// Escキーと、Escで始まる矢印キーなどを区別するために待つ時間
const escapeTimeout = 50 * time.Millisecond

// Pickはqueryで絞り込んだ選択画面を/dev/ttyに開く。キャンセルされたらokはfalse。
func Pick(items []history.Entry, query string) (selected string, ok bool, err error) {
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
	// 貼り付けの印（bracketed paste）も有効にする。シェルの入力欄でも使うので、終わっても無効に戻さない。
	// 戻すと、次にプロンプトが出るまで、入力欄への貼り付けに含まれる改行で実行されてしまう
	io.WriteString(tty, "\x1b[?1049h\x1b[?7l\x1b[?2004h")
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

	p := newPicker(items, query, time.Now().Unix())
	var in decoder
	for {
		cols, rows, err := term.GetSize(fd)
		if err != nil || cols <= 0 || rows <= 0 {
			cols, rows = 80, 24
		}
		if _, err := io.WriteString(tty, p.render(cols, rows)); err != nil {
			return "", false, fmt.Errorf("端末に書けません: %w", err)
		}

		var timeout <-chan time.Time
		if in.waiting() {
			timeout = time.After(escapeTimeout)
		}
		select {
		case <-stop:
			return "", false, nil
		case <-resize:
		case <-timeout:
			// 続きが来なかった。Esc単独ならキャンセル、それ以外の半端な入力は捨てる
			if in.flush() {
				return "", false, nil
			}
		case b, open := <-input:
			if !open {
				return "", false, nil
			}
			if selected, ok, done := in.feed(p, b); done {
				return selected, ok, nil
			}
		}
	}
}

// decoderは、途中で切れることのある入力をつなぎ、キー操作と貼り付けに分けてpickerに渡す。
type decoder struct {
	pending []byte
	pasting bool
	scanned int // pendingのうち、貼り付けの終わりの印がないと分かっている長さ
}

// waitingは、続きが来るか時間で判断する入力が残っているかを返す。
// 貼り付けの途中は、終わりの印が来るまで待つ。
func (d *decoder) waiting() bool {
	return !d.pasting && len(d.pending) > 0
}

// flushは続きの来なかった入力を捨てる。Esc単独だったらtrueを返す。
func (d *decoder) flush() bool {
	esc := len(d.pending) == 1 && d.pending[0] == 0x1b
	d.pending = nil
	return esc
}

func (d *decoder) feed(p *picker, b []byte) (selected string, ok, done bool) {
	d.pending = append(d.pending, b...)
	for {
		if d.pasting {
			i := bytes.Index(d.pending[d.scanned:], []byte(pasteEnd))
			if i < 0 {
				// 印の途中で切れている場合に備え、末尾は次も調べる
				d.scanned = max(len(d.pending)-len(pasteEnd)+1, 0)
				return "", false, false
			}
			i += d.scanned
			// 前後の改行は、行ごと選んでコピーしたときに付くものなので取り除く
			p.insert(string(bytes.Trim(d.pending[:i], "\r\n")))
			d.pending = d.pending[i+len(pasteEnd):]
			d.pasting, d.scanned = false, 0
		}
		k, n := decodeKey(d.pending)
		if n == 0 {
			return "", false, false
		}
		d.pending = d.pending[n:]
		if k.kind == keyPasteStart {
			d.pasting = true
			continue
		}
		if selected, ok, done := p.handle(k); done {
			return selected, ok, true
		}
	}
}
