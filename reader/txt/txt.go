package txt

import (
	"bufio"
	"errors"
	"io"
	"os"
)

var (
	ErrNoFileInZIP = errors.New("no file in zip")
)

type TXTReader struct {
	ch      chan string
	c       io.Closer
	scanner *bufio.Scanner
}

func NewTXT(path string, chanBuffer int) (*TXTReader, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	ch := make(chan string, chanBuffer)

	scanner := bufio.NewScanner(f)
	go func(scanner *bufio.Scanner) {
		for scanner.Scan() {
			line := scanner.Text()
			ch <- line
		}
		close(ch)
	}(scanner)

	return &TXTReader{ch: ch, c: f, scanner: scanner}, nil
}

func (c *TXTReader) Chan() <-chan string {
	return c.ch
}

func (c *TXTReader) Close() error {
	err := c.c.Close()
	return err
}
