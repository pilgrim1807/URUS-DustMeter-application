package gps

import (
	"bufio"
	"context"
	"encoding/json"
	"io"

	nmea "github.com/adrianmo/go-nmea"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/locators"
)

var _ locators.Locator = (*gps)(nil)

func init() {
	locators.Register("gps", func(opts json.RawMessage) (locators.Locator, error) {
		cfg, err := NewConfigFromJSON(opts)
		if err != nil {
			return nil, err
		}

		port, err := serial.New(serial.Config{
			PortName:   cfg.PortName,
			BaudRate:   serial.BaudRate9600,
			DataBits:   serial.DataBits8,
			StopBits:   serial.StopBits1,
			ParityMode: serial.ParityModeNone,
		})
		if err != nil {
			return nil, err
		}

		return New(port)
	})
}

type gps struct {
	port serial.Serial
}

// New creates new GPS locator instance
func New(port serial.Serial) (locators.Locator, error) {
	return &gps{
		port: port,
	}, nil
}

func (g *gps) Locate(ctx context.Context) (li *locators.LocationInfo, err error) {
	return li, g.port.Transaction(ctx, func(rw io.ReadWriter) error {
		rd := bufio.NewReader(rw)
		for {
			line, err := rd.ReadString('\n')
			if err != nil {
				if err == io.EOF {
					break
				}

				return err
			}
			li, err = handleNMEAMessage(line)
			if err == nil {
				break
			}
			log.Debugf("error handling NMEA message: %s", err)
		}
		return nil
	})
}

func handleNMEAMessage(in string) (*locators.LocationInfo, error) {
	s, err := nmea.Parse(in)
	if err != nil {
		return nil, err
	}

	var (
		latitude, longitude float64
	)
	switch s.DataType() {
	case nmea.TypeRMC:
		m, ok := s.(nmea.RMC)
		if !ok {
			return nil, errors.New("internal error: can't cast to nmea.RMC")
		}

		latitude = m.Latitude
		longitude = m.Longitude

	case nmea.TypeGGA:
		m, ok := s.(nmea.GGA)
		if !ok {
			return nil, errors.New("internal error: can't cast to nmea.GGA")
		}

		latitude = m.Latitude
		longitude = m.Longitude
	default:
		return nil, errors.Errorf("useless message received: message_type=%s", s.DataType())
	}

	return &locators.LocationInfo{
		Latitude:  latitude,
		Longitude: longitude,
	}, nil
}
