package validationx

import (
	"testing"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/stretchr/testify/require"
)

func TestInvalidWhen(t *testing.T) {
	r := require.New(t)

	err := validation.NewError("abc", "msg")

	r.Equal(err, InvalidWhen(true, err).Validate(123))
	r.Equal(nil, InvalidWhen(false, err).Validate(123))
}
