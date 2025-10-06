package email

import (
	"database/sql"
	"database/sql/driver"
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	_ driver.Valuer  = Email{}
	_ fmt.Stringer   = Email{}
	_ gob.GobEncoder = Email{}
	_ json.Marshaler = Email{}

	_ gob.GobDecoder   = &Email{}
	_ json.Unmarshaler = &Email{}
	_ sql.Scanner      = &Email{}

	// ErrBadFormat returns on validation error
	ErrBadFormat = errors.New("email address given have wrong format")

	reEmail = regexp.MustCompile("^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$")
)

// Email type
type Email struct {
	email string
	valid bool
}

// Parse returns new instance of Email object from string
func Parse(email string) (Email, error) {
	e := Email{}
	err := e.ParseAndLoad(email)
	if err != nil {
		return e, err
	}
	return e, nil
}

// MustParse returns new instance of Email object from string or panics
func MustParse(email string) Email {
	e, err := Parse(email)
	if err != nil {
		panic(err)
	}
	return e
}

// ParseAndLoad mainly internal method to fill empty Email object up
func (e *Email) ParseAndLoad(email string) (err error) {
	if email == "" {
		return nil
	}

	if !reEmail.MatchString(email) {
		return ErrBadFormat
	}

	e.email = strings.ToLower(email)
	e.valid = true

	return nil
}

// Scan is a database/sql.Scanner implementation
func (e *Email) Scan(value interface{}) error {
	return e.ParseAndLoad(value.(string))
}

// String returns email as a string
func (e Email) String() string {
	if !e.valid {
		return ""
	}

	return e.email
}

// Value implements
func (e Email) Value() (driver.Value, error) {
	return e.String(), nil
}

// MarshalJSON implements json.Marshaler interface
func (e Email) MarshalJSON() ([]byte, error) {
	return json.Marshal(e.String())
}

// UnmarshalJSON implements json.Unmarshaler interface
func (e *Email) UnmarshalJSON(email []byte) error {
	unquoted, err := strconv.Unquote(string(email))
	if err != nil {
		return err
	}

	return e.ParseAndLoad(unquoted)
}

// GobDecode implements gob.GobDecoder interface
func (e *Email) GobDecode(email []byte) error {
	return e.ParseAndLoad(string(email))
}

// GobEncode implements gob.GobEncoder interface
func (e Email) GobEncode() ([]byte, error) {
	return []byte(e.String()), nil
}

// Equals compares with another Email for equality
func (e *Email) Equals(other *Email) bool {
	// FIXME: when we instantiate email safely everywhere, there'll be no need to normalize it here
	// (currently email is being insatntiated from request params in some places, which results in non normalized valeus)
	return strings.EqualFold(strings.TrimSpace(e.String()), strings.TrimSpace(other.String()))
}
