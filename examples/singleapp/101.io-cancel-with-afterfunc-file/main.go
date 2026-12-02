package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"time"
)

func main() {
	log.SetFlags(log.Lmicroseconds)

	var (
		rootCtx  = context.Background()
		ctx, cxl = context.WithCancel(rootCtx)
	)
	defer cxl()

	if err := run(ctx); err != nil {
		panic(err)
	}
}

func run(pCtx context.Context) error {
	// １秒でタイムアウト
	var (
		ctx, cxl = context.WithTimeout(pCtx, 1*time.Second)
	)
	defer cxl()

	// ファイルを開き、パイプを用意（通常ファイルではDeadlineを設定できないため）
	var (
		file   *os.File
		pr, pw *os.File
		ioDone = make(chan struct{})
		err    error
	)
	if file, err = os.Open("main.go"); err != nil {
		return err
	}
	defer file.Close()

	if pr, pw, err = os.Pipe(); err != nil {
		return err
	}
	defer pr.Close()
	defer pw.Close()

	// AfterFuncでI/Oをキャンセルするように設定
	context.AfterFunc(ctx, func() {
		close(ioDone)
		_ = pr.SetReadDeadline(time.Now())
		log.Println("[context.AfterFunc] I/O Cancel")
	})

	// 書き込み
	go func() {
		var (
			t   = time.NewTicker(200 * time.Millisecond)
			n   int
			buf [1]byte
		)
		defer t.Stop()

		for {
			select {
			case <-ioDone:
				return
			case <-t.C:
				if n, err = file.Read(buf[:]); err != nil {
					log.Println("[Tick] read error:", err)
				}

				if _, err = pw.Write(buf[:n]); err != nil {
					log.Println("[Write] write error:", err)
				}

				log.Printf("[Write] %v", string(buf[:]))
			}
		}
	}()

	// 読み込み
	var (
		n   int
		buf [1]byte
	)
	for {
		n, err = pr.Read(buf[:])

		switch {
		case err == nil:
			if n > 0 {
				log.Printf("[Read ] %v", string(buf[:n]))
			}
		case errors.Is(err, io.EOF):
			log.Println("[Read ] EOF")
			return nil
		case errors.Is(err, os.ErrDeadlineExceeded):
			if ctxErr := ctx.Err(); ctxErr != nil {
				// I/O がキャンセルされた
				log.Println("[Read ] I/O Cancel")
				return nil
			}

			return fmt.Errorf("[Read ] I/O Timeout: %w", err)
		default:
			return fmt.Errorf("(*os.File).Read: %w", err)
		}
	}
}
