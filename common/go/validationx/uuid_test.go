package validationx

import (
	"testing"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
)

func TestNptEmptyUUID(t *testing.T) {
	tcs := []validCase{
		{
			name: "empty UUID with NotEmptyUUID()",
			in:   uuid.Nil,
			rule: NotEmptyUUID(),
		},
		{
			name: "nil UUID with NotEmptyUUID()",
			in:   uuid.UUID{},
			rule: NotEmptyUUID(),
		},
		{
			name:     "valid UUID with NotEmptyUUID()",
			in:       uuid.New(),
			rule:     NotEmptyUUID(),
			expValid: true,
		},
		{
			name:           "not UUID at all with NotEmptyUUID()",
			in:             "blah",
			rule:           NotEmptyUUID(),
			expInternalErr: "UUID must be passed",
		},
	}

	setErrFn := func(r interface{}, err validation.Error) validation.Rule {
		return r.(UUIDRule).ErrorObject(err)
	}

	testValidCases(t, tcs, ErrUUIDIsEmpty, setErrFn)
}

func TestEmptyUUID(t *testing.T) {
	tcs := []validCase{
		{
			name:     "empty UUID with EmptyUUID()",
			in:       uuid.UUID{},
			rule:     EmptyUUID(),
			expValid: true,
		},
		{
			name:     "nil UUID with EmptyUUID()",
			in:       uuid.Nil,
			rule:     EmptyUUID(),
			expValid: true,
		},
		{
			name:           "not UUID at all with EmptyUUID()",
			in:             "blah",
			rule:           EmptyUUID(),
			expInternalErr: "UUID must be passed",
		},
		{
			name: "valid UUID with EmptyUUID()",
			in:   uuid.New(),
			rule: EmptyUUID(),
		},
	}

	setErrFn := func(r interface{}, err validation.Error) validation.Rule {
		return r.(UUIDRule).ErrorObject(err)
	}

	testValidCases(t, tcs, ErrUUIDIsNotEmpty, setErrFn)
}
