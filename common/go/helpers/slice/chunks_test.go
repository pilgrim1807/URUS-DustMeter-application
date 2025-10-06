package slice

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"
)

type BatchSuite struct {
	suite.Suite
}

func (s *BatchSuite) TestChunks() {
	// Generate sample slice of strings
	t := func() (t []string) {
		for i := 0; i < 3; i++ {
			t = append(t, fmt.Sprintf("%d", i))
		}
		return
	}()

	// Split t with chunk sizes of 1,2,3,4,5
	ts := [][]string{}
	for i := 1; i <= len(t)+2; i++ {
		err := IndexChunks(len(t), i, func(start int, end int) error {
			s.Require().Truef(start >= 0, "start >= 0")
			s.Require().Truef(end > 0, "end > 0")
			s.Require().Truef(end-start > 0, "end-start > 0")

			ts = append(ts, t[start:end])
			return nil
		})
		s.Require().NoError(err)
	}

	s.Require().Equal([][]string{
		// chunk size = 1
		[]string{"0"}, []string{"1"}, []string{"2"},

		// chunk size = 2
		[]string{"0", "1"}, []string{"2"},

		// chunk size = 3
		[]string{"0", "1", "2"},

		// chunk size = 4
		[]string{"0", "1", "2"},

		// chunk size = 5
		[]string{"0", "1", "2"},
	}, ts)
}

func (s *BatchSuite) TestCornerCases() {
	err := IndexChunks(10, 0, func(int, int) error { return nil })
	s.Require().Error(err)
	s.Require().Equal(ErrZeroChunkSize, err)
}

func TestBatchSuite(t *testing.T) {
	suite.Run(t, &BatchSuite{})
}
