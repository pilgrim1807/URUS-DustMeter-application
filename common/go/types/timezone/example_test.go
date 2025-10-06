package timezone_test

import (
	"fmt"
	"time"

	"urus.city/common/go/types/timezone"
)

func ExampleTimezone_UnixTimeIn() {
	ts := int64(1616165895)

	tz, err := timezone.NewFromString("MSK")
	if err != nil {
		panic(err)
	}

	tt := tz.UnixTimeIn(ts)
	fmt.Println(tt)
	fmt.Println(tt.Format(time.RFC3339))
	// Output: 2021-03-19 17:58:15 +0300 MSK
	// 2021-03-19T17:58:15+03:00
}
