package location

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/pkg/errors"

	pb "urus.city/common/protobuf/types"
)

var (
	_ fmt.Stringer = (*Location)(nil)
)

// Location ...
type Location struct {
	lat  float64
	long float64
}

// New creates new Location type
func New(lat, long float64) (*Location, error) {
	if lat < -90 || lat > 90 {
		return nil, errors.New("latitude is out of range")
	}

	if long < -180 || long > 180 {
		return nil, errors.New("longitude is out of range")
	}

	l := &Location{
		lat:  lat,
		long: long,
	}
	return l, nil
}

// FromProto creates new Location from protobuf model
func FromProto(in *pb.Location) (*Location, error) {
	return New(in.GetLat(), in.GetLong())
}

// FromString creates new Location type from string
func FromString(in string) (*Location, error) {
	pair := strings.SplitN(in, ",", 2)
	if len(pair) != 2 {
		return nil, errors.Errorf("malformed string: %s", in)
	}

	lat, err := strconv.ParseFloat(pair[0], 64)
	if err != nil {
		return nil, err
	}

	long, err := strconv.ParseFloat(pair[1], 64)
	if err != nil {
		return nil, err
	}

	return New(lat, long)
}

// Latitude ...
func (l *Location) Latitude() float64 {
	return l.lat
}

// Longitude ...
func (l *Location) Longitude() float64 {
	return l.long
}

// String serves to stringify Location object
func (l *Location) String() string {
	return fmt.Sprintf(
		"%s,%s",
		strconv.FormatFloat(l.lat, 'f', -1, 64),
		strconv.FormatFloat(l.long, 'f', -1, 64),
	)
}

// Proto ...
func (l *Location) Proto() (*pb.Location, error) {
	return &pb.Location{
		Lat:  l.lat,
		Long: l.long,
	}, nil
}
