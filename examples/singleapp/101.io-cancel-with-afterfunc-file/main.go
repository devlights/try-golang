package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"sync"
	"time"
)

type File struct {
	f *os.File
	r *os.File
	w *os.File
}

func open(p string) (*File, error) {
	var (
		f   *os.File
		err error
	)
	if f, err = os.Open(p); err != nil {
		return nil, err
	}

	var (
		r *os.File
		w *os.File
	)
	if r, w, err = os.Pipe(); err != nil {
		return nil, err
	}

	return &File{f: f, r: r, w: w}, nil
}

func (f *File) Fread(p []byte) (n int, err error) {
	return f.f.Read(p)
}

func (f *File) Read(p []byte) (n int, err error) {
	return f.r.Read(p)
}

func (f *File) Write(p []byte) (n int, err error) {
	return f.w.Write(p)
}

func (f *File) Close() error {
	var (
		err error
	)
	errors.Join(err, f.w.Close(), f.r.Close(), f.f.Close())

	return err
}

func (f *File) Cancel() {
	_ = f.r.SetReadDeadline(time.Now())
}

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
	var (
		ctx, cxl = context.WithTimeout(pCtx, 1*time.Second)
	)
	defer cxl()

	var (
		file *File
		err  error
	)
	if file, err = open("main.go"); err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	// AfterFuncでI/Oをキャンセルするように設定
	context.AfterFunc(ctx, func() {
		file.Cancel()
		log.Println("[context.AfterFunc] I/O Cancel")
	})

	var (
		errs = make(chan error, 2)
		wg   sync.WaitGroup
	)
	wg.Go(func() {
		errs <- write(ctx, file)
	})
	wg.Go(func() {
		errs <- read(ctx, file)
	})

	wg.Wait()
	close(errs)

	for e := range errs {
		err = errors.Join(err, e)
	}

	if err != nil {
		return err
	}

	return nil
}

func write(ctx context.Context, file *File) error {
	var (
		t   = time.NewTicker(200 * time.Millisecond)
		n   int
		buf [1]byte
		err error
	)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
			if n, err = file.Fread(buf[:]); err != nil {
				return fmt.Errorf("[Tick] read error: %w", err)
			}

			if _, err = file.Write(buf[:n]); err != nil {
				return fmt.Errorf("[Write] write error: %w", err)
			}

			log.Printf("[Write] %v", string(buf[:]))
		}
	}
}

func read(ctx context.Context, file *File) error {
	var (
		n   int
		buf [1]byte
		err error
	)
	for {
		n, err = file.Read(buf[:])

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
				log.Println("[Read ] I/O Cancel")
				return nil
			}

			return fmt.Errorf("[Read ] I/O Timeout: %w", err)
		default:
			return fmt.Errorf("(*os.File).Read: %w", err)
		}
	}
}
