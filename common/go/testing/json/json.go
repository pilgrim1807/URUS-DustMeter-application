package json

import (
	"encoding/json"
	"log"
	"reflect"
)

// Must returns []byte of mashaled data or panics
func Must(data interface{}) []byte {
	j, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		panic(err)
	}

	return j
}

// MustS returns string of mashaled data or panics
func MustS(data interface{}) string {
	return string(Must(data))
}

// Eq allows to compare two JSONs
func Eq(caseName, expected, actual string) bool {
	var o1 interface{}
	var o2 interface{}

	var err error
	err = json.Unmarshal([]byte(expected), &o1)
	if err != nil {
		panic(err)
	}
	err = json.Unmarshal([]byte(actual), &o2)
	if err != nil {
		panic(err)
	}

	f := reflect.DeepEqual(o1, o2)

	if !f {
		log.Printf("[DEBUG][%s] expected `%s` != actual `%s`", caseName, string(expected), string(actual))
	}

	return f
}
