package time_helpers

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHoleyInterval(t *testing.T) {
	r := require.New(t)

	cases := []struct {
		name   string
		insert []TimeInterval
		add    []TimeInterval
		sub    []TimeInterval
		isect  []TimeInterval
		exp    []TimeInterval
	}{
		{
			name: "empty",
			exp:  []TimeInterval{},
		},

		{
			name: "insert: constructed from one interval",
			insert: []TimeInterval{
				NewRightOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			},

			exp: []TimeInterval{
				NewRightOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			},
		},
		{
			name: "insert: adjoint intervals",
			insert: []TimeInterval{
				NewRightOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
				NewRightOpenInterval(mkTime(11, 0, 0), mkTime(12, 0, 0)),
			},

			exp: []TimeInterval{
				NewRightOpenInterval(mkTime(10, 0, 0), mkTime(12, 0, 0)),
			},
		},
		{
			name: "insert: intersecting intervals",
			insert: []TimeInterval{
				NewRightOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
				NewRightOpenInterval(mkTime(10, 30, 0), mkTime(12, 0, 0)),
			},

			exp: []TimeInterval{
				NewRightOpenInterval(mkTime(10, 0, 0), mkTime(12, 0, 0)),
			},
		},
		{
			name: "insert: same interval twice",
			insert: []TimeInterval{
				NewRightOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
				NewRightOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			},

			exp: []TimeInterval{
				NewRightOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			},
		},

		{
			name: "sub: two in the middle",
			insert: []TimeInterval{
				NewRightOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			},

			sub: []TimeInterval{
				NewRightOpenInterval(mkTime(10, 20, 0), mkTime(10, 30, 0)),
				NewRightOpenInterval(mkTime(10, 40, 0), mkTime(10, 50, 0)),
			},

			exp: []TimeInterval{
				NewRightOpenInterval(mkTime(10, 0, 0), mkTime(10, 20, 0)),
				NewRightOpenInterval(mkTime(10, 30, 0), mkTime(10, 40, 0)),
				NewRightOpenInterval(mkTime(10, 50, 0), mkTime(11, 0, 0)),
			},
		},

		{
			name: "add: two",
			insert: []TimeInterval{
				NewRightOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			},

			add: []TimeInterval{
				NewRightOpenInterval(mkTime(11, 10, 0), mkTime(11, 30, 0)),
			},

			exp: []TimeInterval{
				NewRightOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
				NewRightOpenInterval(mkTime(11, 10, 0), mkTime(11, 30, 0)),
			},
		},

		{
			name: "intersect: two",
			insert: []TimeInterval{
				NewRightOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			},

			isect: []TimeInterval{
				NewRightOpenInterval(mkTime(10, 30, 0), mkTime(12, 30, 0)),
			},

			exp: []TimeInterval{
				NewRightOpenInterval(mkTime(10, 30, 0), mkTime(11, 00, 0)),
			},
		},
	}

	for _, c := range cases {
		intvl := EmptyHoleyTimeInterval()
		intvlAdd := EmptyHoleyTimeInterval()
		intvlSub := EmptyHoleyTimeInterval()
		intvlIsect := EmptyHoleyTimeInterval()

		for _, insIvl := range c.insert {
			intvl.InsertRightOpen(insIvl.Start, insIvl.End)
		}

		for _, addIvl := range c.add {
			intvlAdd.InsertRightOpen(addIvl.Start, addIvl.End)
		}

		for _, subIvl := range c.sub {
			intvlSub.InsertRightOpen(subIvl.Start, subIvl.End)
		}

		for _, isectIvl := range c.isect {
			intvlIsect.InsertRightOpen(isectIvl.Start, isectIvl.End)
		}

		intvl.Add(intvlAdd)
		intvl.Sub(intvlSub)
		intvl.Intersect(intvlIsect)

		res := intvl.ToTimeIntervals()

		r.EqualValues(c.exp, res, "case: %v\n[in] add: %v\n[in] sub: %v\nisect: %v\n", c.name, c.add, c.sub)
	}
}
