package fileutils

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCopyFile(t *testing.T) {
	r := require.New(t)

	tempdir, err := ioutil.TempDir("", "")
	r.NoError(err)
	defer os.RemoveAll(tempdir)

	dst := filepath.Join(tempdir, "file.txt")

	err = Copy("testdata/testfile.txt", dst)
	r.NoError(err)

	data, err := os.ReadFile(dst)
	r.NoError(err)
	r.Equal("this is just a dummy test file", string(data))
}
