package structdump

import (
	"fmt"
	"reflect"
)

// HideMode enum type to store mode type
type HideMode uint

const (
	// ModeSkip serves to skip excludeKeys from output
	ModeSkip HideMode = iota

	// ModeMask serves to mask excludeKeys instead of hiding them
	// which useful to identify the key is present without revealing it's value
	ModeMask
)

// MaskedValue is used to specify string to mask sensitive value with
const MaskedValue = "** masked **"

const tagName = "secret"

// DumpMasked just a wrapper on Dump(struct, ModeMask, excludeKeys)
func DumpMasked(t interface{}, excludeKeys ...string) {
	Dump(t, ModeMask, excludeKeys...)
}

// DumpSkipped just a wrapper on Dump(struct, ModeSkip, excludeKeys)
func DumpSkipped(t interface{}, excludeKeys ...string) {
	Dump(t, ModeSkip, excludeKeys...)
}

// Dump prints object as key-value pairs with ability to hide something sensitive
func Dump(t interface{}, mode HideMode, excludeKeys ...string) {
	fmt.Print(dump(t, mode, "", excludeKeys...))
}

// Sdump returns string representation of t with sensitive fields hidden
func Sdump(t interface{}, mode HideMode, excludeKeys ...string) string {
	return dump(t, mode, "", excludeKeys...)
}

func dump(t interface{}, mode HideMode, prefix string, excludeKeys ...string) string {
	res, _ := dumpIsMasked(t, mode, prefix, excludeKeys...)
	return res
}

func dumpIsMasked(t interface{}, mode HideMode, prefix string, excludeKeys ...string) (string, bool) {
	var (
		result   string
		isMasked bool
	)

	s := reflect.ValueOf(t).Elem()
	vType := s.Type()

	for i := 0; i < s.NumField(); i++ {
		f := s.Field(i)
		tag := vType.Field(i).Tag.Get(tagName)

		// There's nothing to do if it can't be represented as an interface
		if !f.CanInterface() {
			continue
		}

		// Mask/Exclude secrets
		if IsStringIn(vType.Field(i).Name, excludeKeys) || tag == "true" {
			if mode == ModeMask {
				isMasked = true
				result += fmt.Sprintf("%s%d: %s %s = %v\n", prefix, i, vType.Field(i).Name, f.Type(), MaskedValue)
			}
			continue
		}

		// Handle the rest
		switch f.Kind() {
		case reflect.Struct:
			if f.CanAddr() {
				addr := f.Addr()

				if addr.CanInterface() {
					a, m := dumpIsMasked(addr.Interface(), mode, prefix+" ", excludeKeys...)
					v := fmt.Sprint(f)
					if m {
						isMasked = true
						v = "{" + MaskedValue + "}"
					}
					b := fmt.Sprintf("%s%d: %s %s = %v\n", prefix, i, vType.Field(i).Name, f.Type(), v)
					result += b + a
				}
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			result += fmt.Sprintf("%s%d: %s %s = %d\n", prefix, i, vType.Field(i).Name, f.Type(), f.Interface())
		default:
			result += fmt.Sprintf("%s%d: %s %s = %#v\n", prefix, i, vType.Field(i).Name, f.Type(), f.Interface())
		}
	}

	return result, isMasked
}

// IsStringIn checks if the string is present in the slice of strings
func IsStringIn(s string, list []string) bool {
	for _, b := range list {
		if b == s {
			return true
		}
	}
	return false
}
