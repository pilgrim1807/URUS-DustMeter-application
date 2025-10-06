package phone

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"
)

type PhoneTestSuite struct {
	suite.Suite
}

// Test all the formats allowed are parsed fine
func (s *PhoneTestSuite) TestPhoneParse() {
	phs := []string{
		"+1 (800) 123-45-67",
		"+1(800)123-45-67",
		"+1(800)123-4567",
		"+1(800)123-45-67",
	}

	for _, n := range phs {
		p, err := Parse(n)
		s.Require().NoError(err)
		s.Require().Equal("+1 (800) 123-45-67", p.String())
	}
}

// Test what will happen on explicitly bad formatted phone numbers
func (s *PhoneTestSuite) TestPhoneParseNegative() {
	phs := []string{
		"+1 (800) 122223-45-67",
		"+1(800)12323454567",
		"+1(800)123-45233467",
		"+1(800)123-45-67333",
		"+1(800)123-45333-67333",
		"+1(123800)123-45-67",
	}

	for _, n := range phs {
		_, err := Parse(n)
		s.Require().Error(err)
	}
}

// Test json marshaling/unmarshaling
func (s *PhoneTestSuite) TestJSONMashalingUnmarshaling() {
	type d struct {
		Tel Phone `json:"tel"`
	}

	ph, err := Parse("+1 (800) 123-45-67")
	s.Require().NoError(err)

	sample := d{
		Tel: ph,
	}

	r, err := json.Marshal(sample)
	s.Require().NoError(err)
	s.Require().Equal(
		`{"tel":"+1 (800) 123-45-67"}`,
		string(r),
	)

	var decoded d
	err = json.Unmarshal(r, &decoded)
	s.Require().NoError(err)
	s.Require().Equal(sample, decoded)
}

func (s *PhoneTestSuite) TestGOBEncodingDecoding() {
	var data bytes.Buffer

	phone, err := Parse("+1 (800) 123-45-67")
	s.Require().NoError(err)

	enc := gob.NewEncoder(&data)
	err = enc.Encode(phone)
	s.Require().NoError(err)

	var decodedPhone Phone
	dec := gob.NewDecoder(&data)
	err = dec.Decode(&decodedPhone)
	s.Require().NoError(err)

	s.Require().Equal(phone, decodedPhone)
}

// Test what happen if empty phone will be passed
func (s *PhoneTestSuite) TestEmpty() {
	ph, err := Parse("")
	s.Require().NoError(err)
	s.Require().Empty(ph.String())
}

// Test proper implementing sql.Scanner and driver.Valuer interfaces
func (s *PhoneTestSuite) TestScanningValueing() {
	phone, err := Parse("+1 (800) 123-45-67")
	s.Require().NoError(err)

	value, err := phone.Value()
	s.Require().NoError(err)

	var scannedPhone Phone
	err = scannedPhone.Scan(value)
	s.Require().NoError(err)

	s.Require().Equal(phone, scannedPhone)
}

func TestPhoneTestSuite(t *testing.T) {
	suite.Run(t, &PhoneTestSuite{})
}
