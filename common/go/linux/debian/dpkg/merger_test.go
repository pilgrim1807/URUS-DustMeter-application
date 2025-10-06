package dpkg

import (
	"fmt"
	"io/ioutil"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMerge(t *testing.T) {
	r := require.New(t)

	// Reading all the parts ...
	var ins = make([][]byte, 3)
	for i := 1; i <= 3; i++ {
		var err error
		ins[i-1], err = ioutil.ReadFile(fmt.Sprintf("testdata/parts/part%d.txt", i))
		r.NoError(err)
	}

	// ... passing them to Merge ...
	mergedData, err := Merge(ins...)
	r.NoError(err)

	// Reading reference file for further comparison
	// NOTE: this test verifies the data presense but their representation
	// in resulting output
	refData, err := ioutil.ReadFile("testdata/parts/merged.txt")
	r.NoError(err)

	// ... lexing it ...
	reference, err := Lex(refData)
	r.NoError(err)

	// ... lexing what we've merged by Merge() invocation
	merged, err := Lex(mergedData)
	r.NoError(err)

	// ... Comparing map elements
	r.ElementsMatch(reference, merged)
}
