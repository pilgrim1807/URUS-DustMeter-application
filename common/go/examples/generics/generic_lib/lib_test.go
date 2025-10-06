package generic_lib

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMap(t *testing.T) {
	r := require.New(t)

	res := Map([]int{1, 3}, func(x int) string {
		return fmt.Sprintf("-%d-", x)
	})

	exp := []string{"-1-", "-3-"}

	r.Equal(exp, res)
}
