package writer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func WriteToFile[T fmt.Stringer](path string, data *[]T) error {
	ext := filepath.Ext(path)
	ext = strings.TrimPrefix(ext, ".")

	err := os.MkdirAll(filepath.Dir(path), os.ModePerm)
	if err != nil {
		return err
	}

	switch ext {
	default:
		return writeCommon[T](path, data)
	}
}

func writeCommon[T fmt.Stringer](path string, data *[]T) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	for _, line := range *data {
		_, err = f.WriteString(line.String() + "\n")
		if err != nil {
			return err
		}
	}

	return nil
}
