package webpack

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"

	//lint:ignore SA1019 (deprecated)
	"golang.org/x/crypto/md4"
)

// ArtefactShouldExist is a tuple of file name and extension that should be named with hash
type ArtefactShouldExist struct {
	FileName, FileExtension string
}

// Asserter (testify/assert)
type Asserter interface {
	NoError(err error, msgAndArgs ...interface{}) bool
	Equal(expected interface{}, actual interface{}, msgAndArgs ...interface{}) bool
}

// AssertHashedArtefacts ensures all the files from shouldExistArtefacts are hashed and created
// by webpack by [name].[hash].[ext] mask
func AssertHashedArtefacts(r Asserter, shouldExistArtefacts []ArtefactShouldExist, dstFiles string) {
	hashedFilesTestCases := shouldExistArtefacts
	hashedFilesSuccess := []ArtefactShouldExist{}
	dst := dstFiles

	fileList, err := getFileList(dst)
	r.NoError(err)

	for _, testCase := range hashedFilesTestCases {
		for _, file := range fileList {
			fileName := filepath.Base(file.name)

			if strings.HasPrefix(fileName, testCase.FileName) && strings.HasSuffix(fileName, testCase.FileExtension) {
				hash, err := md4file(file.name)
				r.NoError(err)

				expFilename := fmt.Sprintf("%s.%s.%s", testCase.FileName, hash[:20], testCase.FileExtension)

				log.Printf("exp: %s, got: %s", expFilename, fileName)

				if _, err := os.Stat(path.Join(dst, expFilename)); err == nil {
					log.Printf(">>>> [  OK  ]: %s (%d bytes; %s)", expFilename, file.info.Size(), path.Base(file.name))
					hashedFilesSuccess = append(hashedFilesSuccess, testCase)
				}
			}
		}
	}

	r.Equal(hashedFilesTestCases, hashedFilesSuccess)
}

// AssertHasHashedArtefacts ensures all the files from shouldExistArtefacts is created
// by webpack by [name].[hash].[ext] mask
func AssertHasHashedArtefacts(r Asserter, shouldExistArtefacts []ArtefactShouldExist, dstFiles string) {
	hashedFilesTestCases := shouldExistArtefacts
	hashedFilesSuccess := []ArtefactShouldExist{}
	dst := dstFiles

	fileList, err := getFileList(dst)
	r.NoError(err)

	for _, testCase := range hashedFilesTestCases {
		for _, file := range fileList {
			fileName := filepath.Base(file.name)

			if strings.HasPrefix(fileName, testCase.FileName) && strings.HasSuffix(fileName, testCase.FileExtension) {
				log.Printf(">>>> [  OK  ]: %s (%d bytes; %s)", fileName, file.info.Size(), path.Base(file.name))
				hashedFilesSuccess = append(hashedFilesSuccess, testCase)
			}
		}
	}

	r.Equal(hashedFilesTestCases, hashedFilesSuccess)
}

// AssertStaticArtefacts ensures all the files from shouldExistFiles are hashed and created
func AssertStaticArtefacts(r Asserter, shouldExistFiles []string, dstFiles string) {
	fileExistenceTestCases := shouldExistFiles
	fileExistenceSuccess := []string{}
	dst := dstFiles

	fileList, err := getFileList(dst)
	r.NoError(err)

	for _, fileName := range fileExistenceTestCases {
		for _, file := range fileList {
			if file.name != path.Join(dst, fileName) {
				continue
			}

			if _, err := os.Stat(path.Join(dst, fileName)); err == nil {
				log.Printf(">>>> [  OK  ]: %s (%d bytes; %s)", fileName, file.info.Size(), path.Base(file.name))
				fileExistenceSuccess = append(fileExistenceSuccess, fileName)
			}
		}
	}

	r.Equal(fileExistenceTestCases, fileExistenceSuccess)
}

type fileInfo struct {
	name string
	info os.FileInfo
}

func getFileList(dst string) ([]fileInfo, error) {
	fileList := []fileInfo{}
	err := filepath.Walk(dst, func(fpath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		fileList = append(fileList, fileInfo{
			name: fpath,
			info: info,
		})

		return nil
	})
	return fileList, err
}

func md4file(filename string) (string, error) {
	h := md4.New()

	data, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}

	_, err = io.Copy(h, bytes.NewReader(data))
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
