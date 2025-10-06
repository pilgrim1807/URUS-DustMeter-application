// Package main is a binary for compacting bbolt databases.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	bboltdb "go.etcd.io/bbolt"
)

func main() {
	var (
		srcPath   string
		dstPath   string
		maxTxSize int64
	)

	flag.StringVar(&srcPath, "src", "", "source bbolt database file (required)")
	flag.StringVar(&dstPath, "dst", "", "destination bbolt database file (required)")
	flag.Int64Var(&maxTxSize, "tx-max-size", 0, "can beused to limit the transactions size")
	flag.Parse()

	if srcPath == "" || dstPath == "" || maxTxSize < 0 {
		flag.Usage()
		os.Exit(1)
	}

	if srcPath == dstPath {
		log.Panicf("src and dst paths must be different")
	}

	err := compact(srcPath, dstPath, maxTxSize)
	if err != nil {
		log.Panicf("compact: %v", err)
	}

	err = printRatio(srcPath, dstPath)
	if err != nil {
		log.Panicf("print ration: %v", err)
	}
}

func compact(srcPath string, dstPath string, maxTxSize int64) error {
	log.Infof("compacting: %v -> %v (max tx size: %v)", srcPath, dstPath, maxTxSize)

	srcExists, err := fileExists(srcPath)
	if err != nil {
		return errors.Wrapf(err, "check src file exists")
	}
	if !srcExists {
		return fmt.Errorf("src file doesn't exist")
	}

	dstExists, err := fileExists(dstPath)
	if err != nil {
		return errors.Wrapf(err, "check dst file exists")
	}
	if dstExists {
		return fmt.Errorf("dst file already exists")
	}

	dbSRC, err := bboltdb.Open(
		srcPath,
		0o644,
		&bboltdb.Options{ReadOnly: true},
	)
	if err != nil {
		return errors.Wrapf(err, "open src DB")
	}
	defer dbSRC.Close()

	dbDST, err := bboltdb.Open(dstPath, 0o600, nil)
	if err != nil {
		return errors.Wrapf(err, "open dst DB")
	}
	defer dbDST.Close()

	err = bboltdb.Compact(dbDST, dbSRC, maxTxSize)
	if err != nil {
		return errors.Wrapf(err, "bbolt compact")
	}

	return nil
}

func printRatio(srcPath string, dstPath string) error {
	srcSize, err := getFilesize(srcPath)
	if err != nil {
		return errors.Wrapf(err, "get src file size")
	}

	dstSize, err := getFilesize(dstPath)
	if err != nil {
		return errors.Wrapf(err, "get dst file size")
	}

	log.Infof(
		"compaction ratio: %v (%v -> %v)",
		float64(srcSize)/float64(dstSize),
		byteCountIEC(srcSize),
		byteCountIEC(dstSize),
	)

	return nil
}

func getFilesize(path string) (int64, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return 0, errors.Wrapf(err, "stat file")
	}

	return fi.Size(), nil
}

func fileExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func byteCountIEC(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB",
		float64(b)/float64(div), "KMGTPE"[exp])
}
