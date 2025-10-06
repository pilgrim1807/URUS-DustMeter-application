package time_helpers

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
	"regexp"
	"time"

	"github.com/lib/pq"
	"github.com/pkg/errors"
)

var (
	_ fmt.Stringer = (*TimeInterval)(nil)
	_ sql.Scanner  = (*TimeInterval)(nil)

	_ driver.Valuer = TimeInterval{}

	tsTzRangeRegex = regexp.MustCompile(`^([\[\(])"([^"]+)",\s*"([^"]+)"([\]\)])$`)
)

// Parse parses time interval string
func (ti *TimeInterval) Parse(t string) error {
	rs := tsTzRangeRegex.FindStringSubmatch(t)

	if len(rs) != 5 {
		return errors.New("parsing error, probaly format mismatch")
	}

	openBrackS := rs[1]
	startS := rs[2]
	endS := rs[3]
	closeBrackS := rs[4]

	tStart, err := pq.ParseTimestamp(time.UTC, startS)
	if err != nil {
		return errors.Wrap(err, "pq ts parser failed")
	}
	ti.Start = tStart

	tEnd, err := pq.ParseTimestamp(time.UTC, endS)
	if err != nil {
		return errors.Wrap(err, "pq ts parser failed")
	}
	ti.End = tEnd

	ti.IsLeftOpen = (openBrackS == "(")
	ti.IsRightOpen = (closeBrackS == ")")

	return nil
}

// Serialize provides string representation of time interval
func (ti TimeInterval) Serialize() string {
	return fmt.Sprintf(
		`%s"%v","%v"%s`,
		parens[pidx{"left", ti.IsLeftOpen}],
		string(pq.FormatTimestamp(ti.Start)),
		string(pq.FormatTimestamp(ti.End)),
		parens[pidx{"right", ti.IsRightOpen}],
	)
}

// Scan implements sql.Scanner interface
func (ti *TimeInterval) Scan(src interface{}) error {
	in := string(src.([]byte))
	return ti.Parse(in)
}

// Value method implements driver.Valuer interface
func (ti TimeInterval) Value() (driver.Value, error) {
	return ti.Serialize(), nil
}
