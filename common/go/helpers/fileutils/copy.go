package fileutils

import (
	"io"
	"os"
)

// Copy copies a file from source to dest and returns an error if any.
func Copy(source string, dest string) error {
	src, err := os.Open(source)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	if err != nil {
		return err
	}

	info, err := os.Stat(source)
	if err != nil {
		return err
	}

	err = os.Chmod(dest, info.Mode())
	if err != nil {
		return err
	}

	return nil
}
