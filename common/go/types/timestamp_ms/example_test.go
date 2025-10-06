package tsms

import (
	"fmt"
	"time"
)

// ExampleFromRFC3339String ...
func ExampleFromRFC3339String() {
	ts, err := FromRFC3339String("2019-01-02T06:04:05.123+03:00")
	if err != nil {
		panic(err)
	}

	fmt.Println(ts)
	// Output: 1546398245123
}

// ExampleTimestampMS_Time ...
func ExampleTimestampMS_Time() {
	ts, err := FromRFC3339String("2019-01-02T06:04:05.123+03:00")
	if err != nil {
		panic(err)
	}

	fmt.Println(ts.Int64())
	fmt.Println(ts.Time().Format(time.RFC3339))
	fmt.Println(ts.Trunc(24 * time.Hour).Time().Format(time.RFC3339))
	// Output: 1546398245123
	// 2019-01-02T03:04:05Z
	// 2019-01-02T00:00:00Z
}
