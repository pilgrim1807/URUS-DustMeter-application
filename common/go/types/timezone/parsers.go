package timezone

import (
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/pkg/errors"
)

var (
	reTimezoneExpr        = `(?P<base>[A-Z]{1,5})((?P<direction>\+|\-)(?P<hours>[0-9]{1,2})(?:\:)?(?P<minutes>[0-9]{2})?)?`
	reTimezoneExtractExpr = regexp.MustCompile(reTimezoneExpr)
	reTimezoneMatchExpr   = regexp.MustCompile(fmt.Sprintf(`^%s$`, reTimezoneExpr))
)

func parseTimezoneName(s string) (base string, offset time.Duration, err error) {
	if !reTimezoneMatchExpr.MatchString(s) {
		err = errors.Errorf("malformed timezone definition: %s", s)
		return
	}

	matches := reTimezoneExtractExpr.FindStringSubmatch(s)
	if len(matches) != 6 {
		err = errors.Errorf("internal error: unexpected extraction result: %#v", matches)
		return
	}
	base = matches[1]
	direction := matches[3]

	hours, err := parseInt64OrZeroFromString(matches[4])
	if err != nil {
		return
	}

	minutes, err := parseInt64OrZeroFromString(matches[5])
	if err != nil {
		return
	}

	switch direction {
	case "+":
		offset = time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute
	case "-":
		offset = -1 * (time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute)
	default:
		offset = 0
		return
	}

	return
}

func parseInt64OrZeroFromString(s string) (int64, error) {
	if s == "" {
		return 0, nil
	}

	return strconv.ParseInt(s, 10, 64)
}
