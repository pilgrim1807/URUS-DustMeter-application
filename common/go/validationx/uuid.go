package validationx

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
	"github.com/pkg/errors"
)

var (
	// ErrUUIDIsNotEmpty ...
	ErrUUIDIsNotEmpty = validation.NewError("not_empty_uuid", "UUID is not empty")

	// ErrUUIDIsEmpty ...
	ErrUUIDIsEmpty = validation.NewError("empty_uuid", "UUID is empty")
)

// UUIDRule ...
type UUIDRule struct {
	empty bool
	err   error
}

// NotEmptyUUID ...
func NotEmptyUUID() UUIDRule {
	return UUIDRule{
		err: ErrUUIDIsEmpty,
	}
}

// EmptyUUID ...
func EmptyUUID() UUIDRule {
	return UUIDRule{
		empty: true,
		err:   ErrUUIDIsNotEmpty,
	}
}

// Validate implements validation.Rule interface
func (r UUIDRule) Validate(x interface{}) error {
	s, ok := x.(uuid.UUID)
	if !ok {
		return validation.NewInternalError(errors.New("UUID must be passed"))
	}

	if (uuid.Nil == s) != r.empty {
		return r.err
	}

	return nil
}

// ErrorObject sets the error struct for the rule.
func (r UUIDRule) ErrorObject(err validation.Error) UUIDRule {
	r.err = err
	return r
}
