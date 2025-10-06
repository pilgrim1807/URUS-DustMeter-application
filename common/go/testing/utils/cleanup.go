package utils

import (
	"fmt"
	"strings"

	"github.com/pkg/errors"
	"github.com/samber/lo"
)

// Cleanup attempts to clean up a list of resources collecting all
// encountered errors.
func Cleanup(builder func(*Cleaner)) error {
	c := &Cleaner{}
	builder(c)
	return c.run()
}

// Cleaner is used to construct a list to be cleaned up.
type Cleaner struct {
	items []cleanerItem
}

type cleanerItem struct {
	name string
	f    func() error
}

// Add adds an item to be cleaned up.
func (c *Cleaner) Add(name string, f func() error) {
	c.items = append(c.items, cleanerItem{
		name: name,
		f:    f,
	})
}

func (c *Cleaner) run() error {
	errs := lo.FilterMap(c.items, func(item cleanerItem, _ int) (string, bool) {
		err := errors.Wrapf(item.f(), item.name)
		if err == nil {
			return "", false
		}

		return err.Error(), true
	})
	if len(errs) == 0 {
		return nil
	}

	return fmt.Errorf("%v", strings.Join(errs, "; "))
}
