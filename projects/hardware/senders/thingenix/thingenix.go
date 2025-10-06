package thingenix

import (
	"context"
	"encoding/json"
	"time"

	cmodels "urus.city/projects/ecomon2/common/models"
	receiverClient "urus.city/projects/ecomon2/receiver/client"
	receiverClientHTTP "urus.city/projects/ecomon2/receiver/client/http"
	"urus.city/projects/hardware/locators"
	"urus.city/projects/hardware/senders"
	"urus.city/projects/hardware/sensors"
)

const (
	userAgent = "ecomon.controller/1.0"
)

func init() {
	senders.Register("thingenix", func(opts json.RawMessage) (senders.Sender, error) {
		cfg, err := NewConfigFromJSON(opts)
		if err != nil {
			return nil, err
		}

		return New(cfg)
	})
}

type thingenixSender struct {
	deviceExtID string
	context     string

	cli receiverClient.Client
}

func (s *thingenixSender) Send(ctx context.Context, ts time.Time, li *locators.LocationInfo, rds []sensors.Reading) error {
	readings := make(map[string]float64)
	for _, rd := range rds {
		var k string
		k += rd.Name
		readings[k] = rd.Value
	}

	latLong := cmodels.LatLong{}
	if li != nil && !li.IsZero() {
		latLong.Lat = li.Latitude
		latLong.Long = li.Longitude
	}

	msg := cmodels.RawMessageV1{
		DeviceExtID: s.deviceExtID,
		Context:     s.context,
		Time:        ts,
		LatLong:     latLong,
		Readings:    readings,
	}

	j, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	payload := &cmodels.RawMessageWrap{
		Version:   1,
		Data:      j,
		Timestamp: ts,
	}

	return s.cli.Store(ctx, payload)
}

// NewWithClient ...
func NewWithClient(cli receiverClient.Client, deviceExtID, context string) (senders.Sender, error) {
	sndr := &thingenixSender{
		cli:         cli,
		deviceExtID: deviceExtID,
		context:     context,
	}
	return sndr, nil
}

// New ...
func New(cfg Config) (senders.Sender, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	sndr, err := receiverClientHTTP.New(cfg.Endpoint, userAgent, cfg.Token)
	if err != nil {
		return nil, err
	}

	return NewWithClient(sndr, cfg.DeviceExtID, cfg.Context)
}
