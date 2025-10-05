package zip

import (
	"archive/zip"
	"bufio"
	"errors"
	"io"
	"log/slog"
)

var (
	ErrNoFileInZIP = errors.New("no file in zip")
)

type ZIPReader struct {
	ch      chan string
	rc      io.ReadCloser
	scanner *bufio.Scanner
}

func NewZIP(path string, chanBuffer int) (*ZIPReader, error) {
	r, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}

	var f *zip.File
	for _, zf := range r.File {
		if zf.FileInfo().IsDir() {
			continue
		}
		f = zf
		break
	}
	if f == nil {
		return nil, ErrNoFileInZIP
	}

	rc, err := f.Open()
	if err != nil {
		return nil, err
	}

	ch := make(chan string, chanBuffer)

	scanner := bufio.NewScanner(rc)
	go func(scanner *bufio.Scanner, ch chan string) {
		for scanner.Scan() {
			line := scanner.Text()
			ch <- line

			if err := scanner.Err(); err != nil {
				slog.Error("scanner error", "error", err)
			}
		}
		close(ch)
	}(scanner, ch)

	return &ZIPReader{ch: ch, rc: rc, scanner: scanner}, nil
}

func (c *ZIPReader) Chan() <-chan string {
	return c.ch
}

func (c *ZIPReader) Close() error {
	err := c.rc.Close()
	return err
}
