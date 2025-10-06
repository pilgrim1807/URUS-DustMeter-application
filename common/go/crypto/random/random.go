package random

import (
	"math/rand"
	"time"
)

var (
	// ALPHALOWER - Alphabet characters lower case
	ALPHALOWER = []rune("abcdefghijklmnopqrstuvwxyz")

	// ALPHAUPPER - Alphabet characters upper case
	ALPHAUPPER = []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZ")

	// NUMERIC - numbers from 0 to 9
	NUMERIC = []rune("0123456789")

	// ALPHANUMERIC - Alphabet characters(both of upper and lower cases) + numbers
	ALPHANUMERIC = sumSlices(sumSlices(ALPHALOWER, ALPHAUPPER), NUMERIC)

	// SPECIAL characters like ! or *
	SPECIAL = []rune("!#$%&'()*+,-./:;<=>?@[]^_`{|}~\\")

	// ALL - ALPHALOWER + ALPHAUPPER + NUMERIC + SPECIAL
	ALL = sumSlices(ALPHANUMERIC, SPECIAL)
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

func sumSlices(a, b []rune) []rune {
	c := make([]rune, len(a)+len(b))

	copy(c, a)

	for i, x := range b {
		c[len(a)+i] = x
	}

	return c
}

// GenerateString generates pseudo-random string
func GenerateString(chars []rune, length int) string {
	s := make([]rune, length)
	for i := range s {
		s[i] = chars[rand.Intn(len(chars))]
	}

	return string(s)
}
