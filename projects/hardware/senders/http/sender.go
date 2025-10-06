package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/go/helpers/slice"
	"urus.city/projects/hardware/locators"
	"urus.city/projects/hardware/senders"
	"urus.city/projects/hardware/senders/http/registry"
	"urus.city/projects/hardware/sensors"

	// Import schemas
	_ "urus.city/projects/hardware/senders/http/schemata/mosreg"
	_ "urus.city/projects/hardware/senders/http/schemata/thingenix"
)

func init() {
	senders.Register("http", func(opts json.RawMessage) (senders.Sender, error) {
		cfg, err := NewConfigFromJSON(opts)
		if err != nil {
			return nil, err
		}

		return New(cfg)
	})
}

var (
	_ senders.Sender = (*httpSender)(nil)

	log = logrus.WithFields(logrus.Fields{
		"kind": "sender",
		"name": "http",
	})
)

const (
	userAgent                      = "ecomon.controller/1.0"
	defaultPacketSensorsAmount int = 1024
)

type httpSender struct {
	cfg Config
}

// New ...
func New(cfg Config) (senders.Sender, error) {
	return &httpSender{
		cfg: cfg,
	}, cfg.Validate()
}

func (hs *httpSender) Send(ctx context.Context, ts time.Time, li *locators.LocationInfo, rds []sensors.Reading) error {
	whitelisted := []sensors.Reading{}
	if len(hs.cfg.SensorWhitelist) == 0 {
		whitelisted = rds
	} else {
		for _, rd := range rds {
			if _, ok := hs.cfg.SensorWhitelist[rd.Name]; ok {
				whitelisted = append(whitelisted, rd)
			}
		}
	}
	log.WithFields(logrus.Fields{
		"message": "condition",
	}).Tracef("whitelisting %d sensors", len(whitelisted))

	msg, err := registry.New(hs.cfg.Schema)
	if err != nil {
		return errors.Wrap(err, "error retrieving schema constructor")
	}

	maxSensors := defaultPacketSensorsAmount
	if hs.cfg.MaxSensorsPerPacket > 0 {
		maxSensors = int(hs.cfg.MaxSensorsPerPacket)
	}

	log.Debugf("max_sensors_per_packet is set to %d", maxSensors)
	return slice.IndexChunks(len(whitelisted), maxSensors, func(start, end int) error {
		payload, err := msg(hs.cfg.DeviceExtID, ts, li, whitelisted[start:end])
		if err != nil {
			return errors.Wrap(err, "error marshaling message payload")
		}

		log.WithFields(logrus.Fields{
			"message": "payload",
		}).Tracef("%#v", string(payload))

		req, err := newRequest(ctx, hs.cfg.Method, hs.cfg.Endpoint, hs.cfg.GetParameterName, payload)
		if err != nil {
			return errors.Wrap(err, "error forming HTTP request")
		}
		req.Header.Set("User-Agent", userAgent)

		for hdr, val := range hs.cfg.HTTPRequestHeaders {
			req.Header.Set(hdr, val)
		}

		client := http.Client{
			Timeout: hs.cfg.HTTPTimeout,
		}

		res, err := client.Do(req)
		if err != nil {
			return errors.Wrap(err, "error performing HTTP request")
		}

		if res.StatusCode < 200 || res.StatusCode > 202 {
			return errors.Errorf("unexpected status code received: expected 200-202 but got %d", res.StatusCode)
		}
		log.Debugf("data was sent to `%s` with `%s` schema", hs.cfg.Endpoint, hs.cfg.Schema)
		return nil
	})
}

func newRequest(ctx context.Context, method string, endpoint string, getParameterName string, payload []byte) (*http.Request, error) {
	switch method {
	case "POST", "PUT":
		return http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(payload))
	case "GET":
		req, err := http.NewRequestWithContext(ctx, method, endpoint, nil)
		if err != nil {
			return nil, err
		}

		q := req.URL.Query()
		q.Add(getParameterName, string(payload))
		req.URL.RawQuery = q.Encode()

		return req, nil
	}
	return nil, errors.Errorf("unexpected method `%s`", method)
}
