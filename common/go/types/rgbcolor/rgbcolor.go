package rgbcolor

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrInvalidColorFormat is the error returned if the string to parse is not passing sanity checks
var ErrInvalidColorFormat = errors.New("invalid color format. 6 hex-digits format is the only supported")

// RGBColor type impelemnts RGB serialization/deserialization
type RGBColor struct {
	r uint8
	g uint8
	b uint8
}

// NewRGBColor creates new RGBColor object
func NewRGBColor(r, g, b uint8) RGBColor {
	return RGBColor{
		r: r,
		g: g,
		b: b,
	}
}

// NewRGBColorFromString parses RGB color from string in a form of #112233
func NewRGBColorFromString(s string) (RGBColor, error) {
	if len(s) != 7 || !strings.HasPrefix(s, "#") {
		return RGBColor{}, ErrInvalidColorFormat
	}

	s = strings.TrimPrefix(s, "#")

	r, err := strconv.ParseUint(s[0:2], 16, 8)
	if err != nil {
		return RGBColor{}, err
	}

	g, err := strconv.ParseUint(s[2:4], 16, 8)
	if err != nil {
		return RGBColor{}, err
	}

	b, err := strconv.ParseUint(s[4:6], 16, 8)
	if err != nil {
		return RGBColor{}, err
	}

	return NewRGBColor(uint8(r), uint8(g), uint8(b)), nil
}

// String ...
func (c RGBColor) String() string {
	return fmt.Sprintf("#%02x%02x%02x", c.r, c.g, c.b)
}

// GetRed returns red channel.
func (c RGBColor) GetRed() uint8 {
	return c.r
}

// GetGreen returns green channel.
func (c RGBColor) GetGreen() uint8 {
	return c.g
}

// GetBlue returns blue channel.
func (c RGBColor) GetBlue() uint8 {
	return c.b
}

// MarshalJSON ...
func (c RGBColor) MarshalJSON() ([]byte, error) {
	s := strconv.Quote(c.String())
	return []byte(s), nil
}

// UnmarshalJSON ...
func (c *RGBColor) UnmarshalJSON(b []byte) error {
	s, err := strconv.Unquote(string(b))
	if err != nil {
		return err
	}

	*c, err = NewRGBColorFromString(s)
	return err
}
