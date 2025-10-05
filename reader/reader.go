package reader

import (
	"errors"
	"io"
	txt_reader "ip-aggregation/reader/txt"
	zip_reader "ip-aggregation/reader/zip"
	"path/filepath"
)

var (
	ErrUnsupportedArchiveExtension = errors.New("unsupported archive extension")
)

type ChanCloser interface {
	Chan() <-chan string
	io.Closer
}

func ReadLinesChanByPath(path string, chanBuffer int) (ChanCloser, error) {
	ext := filepath.Ext(path)

	switch ext {
	case ".txt":
		return txt_reader.NewTXT(path, chanBuffer)
	case ".zip":
		return zip_reader.NewZIP(path, chanBuffer)
	default:
		return nil, ErrUnsupportedArchiveExtension
	}
}

// func OpenTAR(path string) (io.ReadCloser, error) {
// 	r, err := tar.OpenReader(path)
// 	if err != nil {
// 		return nil, err
// 	}
// }

// func FindFirstFile(file *os.File) {
// 	for _, f := range file {
// 		if !f.FileInfo().IsDir() {
// 			return
// 		}

// 	}
// }
