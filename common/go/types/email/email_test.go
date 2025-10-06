package email

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"
)

type EmailTestSuite struct {
	suite.Suite
}

// Test all the formats allowed are parsed fine
func (s *EmailTestSuite) TestEmailParse() {
	emails := []string{
		"stub@stub.urusit.com",
		"STUB@STUB.URUSIT.COM",
	}

	for _, n := range emails {
		p, err := Parse(n)
		s.Require().NoError(err)
		s.Require().Equal("stub@stub.urusit.com", p.String())
	}
}

// Test what will happen on explicitly bad formatted email addresses
func (s *EmailTestSuite) TestEmailTestSuiteNegative() {
	emails := []string{
		"example.com",
		"example",
		"test@",
	}

	for _, n := range emails {
		_, err := Parse(n)
		s.Require().Error(err)
	}
}

// Test json marshaling/unmarshaling
func (s *EmailTestSuite) TestJSONMashalingUnmarshaling() {
	type d struct {
		Email Email `json:"email"`
	}

	e, err := Parse("test@stub.urusit.com")
	s.Require().NoError(err)

	sample := d{
		Email: e,
	}

	r, err := json.Marshal(sample)
	s.Require().NoError(err)
	s.Require().Equal(
		`{"email":"test@stub.urusit.com"}`,
		string(r),
	)

	var decoded d
	err = json.Unmarshal(r, &decoded)
	s.Require().NoError(err)
	s.Require().Equal(sample, decoded)
}

func (s *EmailTestSuite) TestGOBEncodingDecoding() {
	var data bytes.Buffer

	e, err := Parse("test@stub.urusit.com")
	s.Require().NoError(err)

	enc := gob.NewEncoder(&data)
	err = enc.Encode(e)
	s.Require().NoError(err)

	var decodedEmail Email
	dec := gob.NewDecoder(&data)
	err = dec.Decode(&decodedEmail)
	s.Require().NoError(err)

	s.Require().Equal(e, decodedEmail)
}

// Test what happen if empty email will be passed
func (s *EmailTestSuite) TestEmpty() {
	e, err := Parse("")
	s.Require().NoError(err)
	s.Require().Empty(e.String())
}

// Test proper implementing sql.Scanner and driver.Valuer interfaces
func (s *EmailTestSuite) TestScanningValueing() {
	e, err := Parse("test@stub.urusit.com")
	s.Require().NoError(err)

	value, err := e.Value()
	s.Require().NoError(err)

	var scannedEmail Email
	err = scannedEmail.Scan(value)
	s.Require().NoError(err)

	s.Require().Equal(e, scannedEmail)
}

func TestEmailTestSuite(t *testing.T) {
	suite.Run(t, &EmailTestSuite{})
}
