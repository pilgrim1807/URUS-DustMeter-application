package phone

import (
	"database/sql"
	"database/sql/driver"
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
)

var (
	_ driver.Valuer  = Phone{}
	_ fmt.Stringer   = Phone{}
	_ gob.GobEncoder = Phone{}
	_ json.Marshaler = Phone{}

	_ gob.GobDecoder   = &Phone{}
	_ json.Unmarshaler = &Phone{}
	_ sql.Scanner      = &Phone{}

	rePhoneNumber = regexp.MustCompile(`^\+?(\d{1,4})\s*\((\d{3})\)\s*(\d{3})\-?(\d{2})\-?(\d{2})$`)
)

// Phone type
type Phone struct {
	country string
	region  string
	number1 string
	number2 string
	number3 string
	valid   bool
}

// Parse returns new instance of Phone object from string
func Parse(tel string) (Phone, error) {
	p := Phone{}
	err := p.ParseAndLoad(tel)
	return p, err
}

// MustParse creates new instance Phone object or panics
func MustParse(tel string) Phone {
	p, err := Parse(tel)
	if err != nil {
		panic(err)
	}

	return p
}

// ParseAndLoad mainly internal method to fill empty *Phone object up
func (p *Phone) ParseAndLoad(tel string) (err error) {
	if tel == "" {
		return nil
	}

	s := rePhoneNumber.FindStringSubmatch(tel)

	if len(s) != 6 {
		return errors.New("wrong phone number format")
	}

	p.country = s[1]
	p.region = s[2]
	p.number1 = s[3]
	p.number2 = s[4]
	p.number3 = s[5]

	p.valid = true

	return nil
}

// Scan is a database/sql.Scanner implementation
func (p *Phone) Scan(value interface{}) error {
	return p.ParseAndLoad(value.(string))
}

// String returns phone number as a string
func (p Phone) String() string {
	if !p.valid {
		return ""
	}

	return fmt.Sprintf("+%s (%s) %s-%s-%s", p.country, p.region, p.number1, p.number2, p.number3)
}

// URL returns tel-URL to display over the web
func (p Phone) URL() string {
	if !p.valid {
		return ""
	}

	return fmt.Sprintf("tel:+%s%s%s%s%s", p.country, p.region, p.number1, p.number2, p.number3)
}

// Value implements
func (p Phone) Value() (driver.Value, error) {
	return p.String(), nil
}

// MarshalJSON implements json.Marshaler interface
func (p Phone) MarshalJSON() ([]byte, error) {
	return json.Marshal(p.String())
}

// UnmarshalJSON implements json.Unmarshaler interface
func (p *Phone) UnmarshalJSON(tel []byte) error {
	unquoted, err := strconv.Unquote(string(tel))
	if err != nil {
		return err
	}

	return p.ParseAndLoad(unquoted)
}

// GobDecode implements gob.GobDecoder interface
func (p *Phone) GobDecode(tel []byte) error {
	return p.ParseAndLoad(string(tel))
}

// GobEncode implements gob.GobEncoder interface
func (p Phone) GobEncode() ([]byte, error) {
	return []byte(p.String()), nil
}
