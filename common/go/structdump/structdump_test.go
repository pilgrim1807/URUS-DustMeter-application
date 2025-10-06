package structdump

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDumpNoExcludes(t *testing.T) {
	r := require.New(t)

	expectedResult := `0: Field string = "value"
1: Password string = "Very secret password"
`
	type blah struct {
		Field    string
		Password string
	}

	b := &blah{
		Field:    "value",
		Password: "Very secret password",
	}

	r.Equal(expectedResult, dump(b, ModeSkip, ""))
}

func TestDumpWithExcludes(t *testing.T) {
	r := require.New(t)

	expectedResult := `0: Field string = "value"
`
	type blah struct {
		Field    string
		Password string
	}

	b := &blah{
		Field:    "value",
		Password: "Very secret password",
	}

	r.Equal(expectedResult, dump(b, ModeSkip, "", "Password"))
}

func TestDumpWithMasking(t *testing.T) {
	r := require.New(t)

	expectedResult := fmt.Sprintf(`0: Field string = "value"
1: Password string = %s
`, MaskedValue)
	type blah struct {
		Field    string
		Password string
	}

	b := &blah{
		Field:    "value",
		Password: "Very secret password",
	}

	r.Equal(expectedResult, dump(b, ModeMask, "", "Password"))
}

func TestDumpByTags(t *testing.T) {
	r := require.New(t)

	expectedResult := fmt.Sprintf(`0: Field string = "value"
1: Password string = %s
`, MaskedValue)
	type blah struct {
		Field    string
		Password string `secret:"true"`
	}

	b := &blah{
		Field:    "value",
		Password: "Very secret password",
	}

	r.Equal(expectedResult, dump(b, ModeMask, ""))
}

type FieldType struct {
	TestField string
}

func (f FieldType) String() string {
	return f.TestField
}

func TestNestedTypes(t *testing.T) {
	r := require.New(t)

	expectedResult := "0: Field structdump.FieldType = blah\n 0: TestField string = \"blah\"\n"

	type blah struct {
		Field FieldType
	}

	b := &blah{
		Field: FieldType{
			TestField: "blah",
		},
	}

	r.Equal(expectedResult, dump(b, ModeMask, ""))
}

func TestNestedMaskedTypes(t *testing.T) {
	r := require.New(t)

	expectedResult := `
0: NestedFieldType1 structdump.NestedFieldType1 = {** masked **}
 0: NestedFieldType2 structdump.NestedFieldType2 = {** masked **}
  0: TestField2 string = ** masked **
 1: TestField1 string = "blah1"
1: FieldType structdump.FieldType = blah
 0: TestField string = "blah"
`[1:]

	type (
		NestedFieldType2 struct {
			TestField2 string `secret:"true"`
		}

		NestedFieldType1 struct {
			NestedFieldType2

			TestField1 string
		}

		blah struct {
			NestedFieldType1

			FieldType
		}
	)

	b := &blah{
		NestedFieldType1: NestedFieldType1{
			NestedFieldType2: NestedFieldType2{
				TestField2: "blah2",
			},
			TestField1: "blah1",
		},

		FieldType: FieldType{
			TestField: "blah",
		},
	}

	r.Equal(expectedResult, dump(b, ModeMask, ""))
}

func TestFieldsRepresentation(t *testing.T) {
	r := require.New(t)

	type blah struct {
		FieldString      string
		FieldStringSlice []string
		FieldByteSlice   []byte
		FieldInt         int
		FieldInt8        int8
		FieldInt16       int16
		FieldInt32       int32
		FieldInt64       int64
		FieldUint        uint
		FieldUint8       uint8
		FieldUint16      uint16
		FieldUint32      uint32
		FieldUint64      uint64
	}

	b := &blah{
		FieldString:      "test string",
		FieldStringSlice: []string{"test", "string", "slice"},
		FieldByteSlice:   []byte("test byte slice"),
		FieldInt:         2,
		FieldInt8:        127,
		FieldInt16:       32767,
		FieldInt32:       2147483647,
		FieldInt64:       99999,
		FieldUint:        2,
		FieldUint8:       255,
		FieldUint16:      65535,
		FieldUint32:      4294967295,
		FieldUint64:      99999,
	}

	expectedResult := strings.Join([]string{
		`0: FieldString string = "test string"`,
		`1: FieldStringSlice []string = []string{"test", "string", "slice"}`,
		`2: FieldByteSlice []uint8 = []byte{0x74, 0x65, 0x73, 0x74, 0x20, 0x62, 0x79, 0x74, 0x65, 0x20, 0x73, 0x6c, 0x69, 0x63, 0x65}`,
		`3: FieldInt int = 2`,
		`4: FieldInt8 int8 = 127`,
		`5: FieldInt16 int16 = 32767`,
		`6: FieldInt32 int32 = 2147483647`,
		`7: FieldInt64 int64 = 99999`,
		`8: FieldUint uint = 2`,
		`9: FieldUint8 uint8 = 255`,
		`10: FieldUint16 uint16 = 65535`,
		`11: FieldUint32 uint32 = 4294967295`,
		`12: FieldUint64 uint64 = 99999`,
	}, "\n") + "\n"
	r.Equal(expectedResult, dump(b, ModeMask, ""))
}
