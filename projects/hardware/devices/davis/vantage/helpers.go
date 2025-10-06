package vantage

import (
	"encoding/binary"
	"io"
	"io/ioutil"
)

func hgToPa(hg float64) float64 {
	return hg / 0.00029529980164712
}

func fToC(f float64) float64 {
	return (f - 32) * 5 / 9
}

func mph2ms(mph float64) float64 {
	return mph * 0.447
}

func skipBytes(r io.Reader, count int64) error {
	_, err := io.CopyN(ioutil.Discard, r, count)
	return err
}

func writePadding[T any](wrtr io.Writer, paddingData T, count int) error {
	for i := 0; i < count; i++ {
		err := binary.Write(wrtr, binary.LittleEndian, paddingData)
		if err != nil {
			return err
		}
	}
	return nil
}
