package users

import (
	"os/user"
	"strconv"

	"github.com/pkg/errors"
)

// User ...
type User struct {
	Username string
	UID      int
	GID      int
}

// UserProvider ...
type UserProvider interface {
	Lookup(username string) (User, error)
}

type userProvider struct{}

var _ UserProvider = (*userProvider)(nil)

// NewUserProvider ...
func NewUserProvider() UserProvider {
	return &userProvider{}
}

// Lookup ...
func (p *userProvider) Lookup(username string) (User, error) {
	var u User

	usr, err := user.Lookup(username)
	if err != nil {
		return u, errors.Wrap(err, "user lookup")
	}

	uid, err := strconv.Atoi(usr.Uid)
	if err != nil {
		return u, errors.Wrap(err, "strconv uid")
	}

	gid, err := strconv.Atoi(usr.Gid)
	if err != nil {
		return u, errors.Wrap(err, "strconv gid")
	}

	return User{
		Username: u.Username,
		UID:      uid,
		GID:      gid,
	}, nil
}
