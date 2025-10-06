package utils

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCleanup(t *testing.T) {
	r := require.New(t)

	called := 0

	err := Cleanup(func(c *Cleaner) {
		c.Add("no-err-1", func() error {
			called++
			return nil
		})

		c.Add("w-err-1", func() error {
			called++
			return fmt.Errorf("err1")
		})

		c.Add("no-err-2", func() error {
			called++
			return nil
		})

		c.Add("w-err-2", func() error {
			called++
			return fmt.Errorf("err2")
		})
	})
	r.Error(err)
	r.ErrorContains(err, "w-err-1: err1")
	r.ErrorContains(err, "w-err-2: err2")
	r.Equal(4, called)

	// no errors
	err = Cleanup(func(c *Cleaner) {
		c.Add("no-err-1", func() error {
			called++
			return nil
		})

		c.Add("no-err-2", func() error {
			called++
			return nil
		})
	})
	r.NoError(err)

	// no items
	err = Cleanup(func(c *Cleaner) {})
	r.NoError(err)
}
