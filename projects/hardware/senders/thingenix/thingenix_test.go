package thingenix

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	cmodels "urus.city/projects/ecomon2/common/models"
	"urus.city/projects/ecomon2/receiver/client/fake"
	"urus.city/projects/hardware/locators"
	"urus.city/projects/hardware/sensors"
)

func (s *thingenixSenderTestSuite) TestSend() {
	const (
		deviceExtID   = "test-device-id"
		deviceContext = "test-device-context"
	)

	cliMock := &fake.Fake{}
	client, err := NewWithClient(cliMock, deviceExtID, deviceContext)
	s.Require().NoError(err)

	rds := []sensors.Reading{
		{
			Name:  "sensor0_value",
			Value: 111,
		},
	}

	err = client.Send(
		context.Background(),
		time.Date(2019, 1, 1, 23, 14, 11, 0, time.UTC),
		&locators.LocationInfo{
			Latitude:  13.14,
			Longitude: 15.16,
		},
		rds,
	)

	s.Require().NoError(err)

	msgs := cliMock.GetMessages()
	s.Require().Len(msgs, 1)

	msg, err := msgs[0].GetRawMessage()
	s.Require().NoError(err)
	s.Require().Equal(msg.GetReadings(), map[string]float64{"sensor0_value": 111})

	s.Require().Equal(deviceExtID, msg.GetDeviceExtID())
	s.Require().Equal(deviceContext, msg.GetContext())
	s.Require().Equal(cmodels.LatLong{
		Lat:  13.14,
		Long: 15.16,
	}, msg.GetLatLong())
}

type thingenixSenderTestSuite struct {
	suite.Suite
}

func TestRunThingenixSenderTestSuite(t *testing.T) {
	suite.Run(t, &thingenixSenderTestSuite{})
}
