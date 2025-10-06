package paramsmap

import (
	"os"
	"testing"

	"github.com/stretchr/testify/suite"
)

func (s *paramsMapTestSuite) TestFromYAML() {
	type testCase struct {
		name   string
		in     []byte
		expOut ParamsMap
		expErr string
	}

	tcs := []testCase{
		{
			name: "valid yaml",
			in:   s.readfile("testdata/valid.yaml"),
			expOut: ParamsMap{
				"test_key1": ParamsMap{
					"test_list":  []interface{}{1, 2, 3},
					"test_value": "blah",
					"test_map": ParamsMap{
						"test_map_value": "something",
					},
				},
				"test_key2": "something else",
			},
		},
		{
			name:   "invalid yaml",
			in:     s.readfile("testdata/invalid.yaml"),
			expOut: nil,
			expErr: "yaml: unmarshal errors",
		},
	}

	for _, tc := range tcs {
		s.Run(tc.name, func() {
			pmap, err := FromYAML(tc.in)
			if len(tc.expErr) > 0 {
				s.Require().ErrorContains(err, tc.expErr)
			} else {
				s.Require().NoError(err)
				s.Require().Equal(tc.expOut, pmap)
			}
		})
	}
}

func (s *paramsMapTestSuite) TestFromYAMLFile() {
	type testCase struct {
		name   string
		in     string
		expOut ParamsMap
		expErr string
	}

	tcs := []testCase{
		{
			name: "valid yaml",
			in:   "testdata/valid.yaml",
			expOut: ParamsMap{
				"test_key1": ParamsMap{
					"test_list":  []interface{}{1, 2, 3},
					"test_value": "blah",
					"test_map": ParamsMap{
						"test_map_value": "something",
					},
				},
				"test_key2": "something else",
			},
		},
		{
			name:   "invalid yaml",
			in:     "testdata/invalid.yaml",
			expErr: "yaml: unmarshal errors",
		},
		{
			name:   "file not found",
			in:     "testdata/notexists.yaml",
			expErr: "no such file",
		},
	}

	for _, tc := range tcs {
		s.Run(tc.name, func() {
			pmap, err := FromYAMLFile(tc.in)
			if len(tc.expErr) > 0 {
				s.Require().ErrorContains(err, tc.expErr)
			} else {
				s.Require().NoError(err)
				s.Require().Equal(tc.expOut, pmap)
			}
		})
	}
}

func (s *paramsMapTestSuite) TestToStruct() {
	type testMap struct {
		TestMapValue string `mapstructure:"test_map_value"`
	}

	type testKey struct {
		TestList  []int   `mapstructure:"test_list"`
		TestValue string  `mapstructure:"test_value"`
		TestMap   testMap `mapstructure:"test_map"`
	}

	type testStruct struct {
		TestKey1 testKey `mapstructure:"test_key1"`
		TestKey2 string  `mapstructure:"test_key2"`
	}

	type testStruct2 struct {
		TestKey1 testKey `mapstructure:"test_key1"`
	}

	type testCase struct {
		name   string
		in     ParamsMap
		out    any
		expOut any
		expErr string
	}

	tcs := []testCase{
		{
			name: "valid map",
			in: ParamsMap{
				"test_key1": ParamsMap{
					"test_list":  []interface{}{1, 2, 3},
					"test_value": "blah",
					"test_map": ParamsMap{
						"test_map_value": "something",
					},
				},
				"test_key2": "something else",
			},
			out: testStruct{},
			expOut: testStruct{
				TestKey1: testKey{
					TestList:  []int{1, 2, 3},
					TestValue: "blah",
					TestMap: testMap{
						TestMapValue: "something",
					},
				},
				TestKey2: "something else",
			},
		},
		{
			name: "unexpected value in map",
			in: ParamsMap{
				"test_key1": ParamsMap{
					"test_list":  []interface{}{1, 2, 3},
					"test_value": "blah",
					"test_map": ParamsMap{
						"test_map_value": "something",
					},
				},
				"test_key2": "something else",
			},
			out:    testStruct2{},
			expErr: "invalid keys: test_key2",
		},
		{
			name:   "empty map",
			in:     ParamsMap{},
			out:    testStruct{},
			expErr: "has unset fields: test_key1, test_key2",
		},
	}

	for _, tc := range tcs {
		s.Run(tc.name, func() {
			err := tc.in.ToStruct(&tc.out)
			if len(tc.expErr) > 0 {
				s.Require().ErrorContains(err, tc.expErr)
			} else {
				s.Require().NoError(err)
				s.Require().Equal(tc.expOut, tc.out)
			}
		})
	}
}

type paramsMapTestSuite struct {
	suite.Suite
}

func (s *paramsMapTestSuite) readfile(name string) []byte {
	data, err := os.ReadFile(name)
	s.Require().NoError(err)
	return data
}

func TestParamsMapTestSuite(t *testing.T) {
	suite.Run(t, &paramsMapTestSuite{})
}
