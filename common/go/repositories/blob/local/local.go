package local

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"path"
	"time"

	"github.com/pkg/errors"

	"urus.city/common/go/repositories/blob"
)

var _ blob.Repository = (*local)(nil)

type local struct {
	dir             string
	publicURLFormat string
}

// New ...
func New(dir, publicURLFormat string) blob.Repository {
	return &local{
		dir:             dir,
		publicURLFormat: publicURLFormat,
	}
}

func (l *local) Put(ctx context.Context, p string, rd io.Reader, length int64) error {
	err := os.MkdirAll(path.Join(l.dir, path.Dir(p)), 0755)
	if err != nil {
		return err
	}

	fp, err := os.Create(path.Join(l.dir, p))
	if err != nil {
		return err
	}
	defer fp.Close()

	n, err := io.Copy(fp, rd)
	if err != nil {
		return err
	}

	if length != n {
		return errors.Errorf("size missmatch: expected size=%d; actual=%d", length, n)
	}

	return err
}

func (l *local) Get(ctx context.Context, p string) (io.Reader, error) {
	fp, err := os.Open(path.Join(l.dir, p))
	if err != nil {
		return nil, err
	}
	defer fp.Close()

	data, err := ioutil.ReadAll(fp)
	if err != nil {
		return nil, err
	}

	return bytes.NewReader(data), nil
}

func (l *local) GetSignedURL(ctx context.Context, path string, expAt time.Time) (string, error) {
	return "", errors.New("not implemented")
}

func (l *local) GetPublicURL(ctx context.Context, path string) (string, error) {
	return fmt.Sprintf(l.publicURLFormat, path), nil
}
