package rgbcolor

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/stretchr/testify/suite"
)

type RGBColorTestSuite struct {
	suite.Suite
}

func (s *RGBColorTestSuite) TestValidColorFromString() {
	c, err := NewRGBColorFromString("#228B22")
	s.Require().NoError(err)
	s.Require().True(c.r == 0x22)
	s.Require().True(c.g == 0x8b)
	s.Require().True(c.b == 0x22)
	s.Require().Equal("#228b22", c.String())
}

func (s *RGBColorTestSuite) TestShortColorFromString() {
	c, err := NewRGBColorFromString("eee")
	s.Require().Error(err)
	s.Require().Equal(ErrInvalidColorFormat, err)
	s.Require().Equal(RGBColor{}, c)
}

func (s *RGBColorTestSuite) TestInvalidColorDefinition() {
	c, err := NewRGBColorFromString("#rgbdes")
	s.Require().Error(err)
	s.Require().IsType(&strconv.NumError{}, err)
	s.Require().Equal(RGBColor{}, c)
}

func (s *RGBColorTestSuite) TestGet_Red_Green_Blue() {
	c, err := NewRGBColorFromString("#1122aa")
	s.Require().NoError(err)
	s.Require().Equal(uint8(0x11), c.GetRed())
	s.Require().Equal(uint8(0x22), c.GetGreen())
	s.Require().Equal(uint8(0xaa), c.GetBlue())
}

func (s *RGBColorTestSuite) TestJSONMarshalUnmarshal() {
	c := &RGBColor{}
	err := json.Unmarshal([]byte(`"#228B22"`), &c)
	s.Require().NoError(err)

	s.Require().Equal("#228b22", c.String())

	j, err := json.Marshal(c)
	s.Require().NoError(err)
	s.Require().Equal([]byte(`"#228b22"`), j)
}

func TestRGBColorTestSuite(t *testing.T) {
	suite.Run(t, &RGBColorTestSuite{})
}
