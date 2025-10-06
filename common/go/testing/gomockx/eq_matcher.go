package gomockx

import (
	"fmt"
	"strings"

	"github.com/golang/mock/gomock"
	"github.com/google/go-cmp/cmp"

	"urus.city/common/go/types/email"
	"urus.city/common/go/types/phone"
)

type eqMatcher struct {
	want any
}

// Eq wraps the default Eq matcher adding a nice diff message.
func Eq(want any) gomock.Matcher {
	return eqMatcher{
		want: want,
	}
}

func (eq eqMatcher) Matches(got any) bool {
	return gomock.Eq(eq.want).Matches(got)
}

func (eq eqMatcher) Got(got any) string {
	return fmt.Sprintf(
		"%v (%T)\nDiff (-got +want):\n%s",
		got,
		got,
		strings.TrimSpace(cmp.Diff(got, eq.want, cmp.AllowUnexported(email.Email{}, phone.Phone{}))),
	)
}

func (eq eqMatcher) String() string {
	return fmt.Sprintf("%v (%T)\n", eq.want, eq.want)
}
