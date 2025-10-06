package mosreg

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/locators"
	"urus.city/projects/hardware/senders"
	"urus.city/projects/hardware/sensors"
)

var (
	_ senders.Sender = (*mosreg)(nil)
)

func init() {
	senders.Register("mosreg", func(opts json.RawMessage) (senders.Sender, error) {
		cfg, err := NewConfigFromJSON(opts)
		if err != nil {
			return nil, err
		}

		return New(cfg)
	})
}

const (
	userAgent = "ecomon.controller/1.0"
)

type mosreg struct {
	cfg Config
}

// New ...
func New(cfg Config) (senders.Sender, error) {
	return &mosreg{
		cfg: cfg,
	}, cfg.Validate()
}

func (m *mosreg) Send(ctx context.Context, ts time.Time, li *locators.LocationInfo, rds []sensors.Reading) error {
	whitelisted := []sensors.Reading{}
	if len(m.cfg.SensorWhitelist) == 0 {
		whitelisted = rds
	} else {
		for _, rd := range rds {
			if _, ok := m.cfg.SensorWhitelist[rd.Name]; ok {
				whitelisted = append(whitelisted, rd)
			}
		}
	}

	msg, err := newMessage(m.cfg.Schema, m.cfg.DeviceExtID, ts, whitelisted)
	if err != nil {
		return errors.Wrap(err, "error marshaling payload")
	}

	req, err := http.NewRequestWithContext(ctx, "POST", m.cfg.Endpoint, bytes.NewReader(msg))
	if err != nil {
		return errors.Wrap(err, "error forming HTTP request")
	}
	req.Header.Set("User-Agent", userAgent)

	client := http.Client{
		Timeout: m.cfg.HTTPTimeout,
	}

	res, err := client.Do(req)
	if err != nil {
		return errors.Wrap(err, "error performing rgis request")
	}

	if res.StatusCode < 200 || res.StatusCode > 202 {
		return errors.Errorf("unexpected status code received: expected 200-202 but got %d", res.StatusCode)
	}
	return nil
}
