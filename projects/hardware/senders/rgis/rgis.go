package rgis

import (
	"context"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/locators"
	"urus.city/projects/hardware/senders"
	"urus.city/projects/hardware/sensors"
)

var (
	_ senders.Sender = (*rgis)(nil)
)

func init() {
	senders.Register("rgis", func(opts json.RawMessage) (senders.Sender, error) {
		cfg, err := NewConfigFromJSON(opts)
		if err != nil {
			return nil, err
		}

		return New(cfg)
	})
}

const (
	userAgent                         = "ecomon.controller/1.0"
	rgisResponseMaxContentLengthBytes = 1024 * 10
)

type rgis struct {
	cfg Config
}

// New ...
func New(cfg Config) (senders.Sender, error) {
	return &rgis{
		cfg: cfg,
	}, cfg.Validate()
}

func (r *rgis) Send(ctx context.Context, ts time.Time, li *locators.LocationInfo, rds []sensors.Reading) error {
	msg := rgisMessage{
		Time:   ts.Unix(),
		PostID: r.cfg.PostID,
	}

	for _, rd := range rds {
		if info, ok := r.cfg.Sensors[rd.Name]; ok {
			msg.Data = append(msg.Data, sensorData{
				Name:    info.AgentName,
				Formula: info.Formula,
				PDK:     info.PDK,
				Val:     rd.Value,
				Unit:    info.UnitName,
			})
		}
	}

	payloadJ, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	payload := string(payloadJ)

	log.Tracef("RGIS message prepared: `%s`", payload)

	req, err := http.NewRequestWithContext(ctx, "GET", r.cfg.Endpoint, nil)
	if err != nil {
		return errors.Wrap(err, "error forming HTTP request")
	}
	req.Header.Set("User-Agent", userAgent)

	q := req.URL.Query()
	q.Add("monitoring", payload)
	req.URL.RawQuery = q.Encode()

	client := http.Client{
		Timeout: r.cfg.HTTPTimeout,
	}

	res, err := client.Do(req)
	if err != nil {
		return errors.Wrap(err, "error performing rgis request")
	}

	if res.ContentLength > rgisResponseMaxContentLengthBytes {
		return errors.Errorf("response content length exceeded: expected >= %d but got %d bytes", rgisResponseMaxContentLengthBytes, res.ContentLength)
	}

	responsePayload, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return errors.Wrap(err, "error reading response payload")
	}
	defer res.Body.Close()

	log.Tracef("received response: status_code=`%d` response_payload=`%s`", res.StatusCode, string(responsePayload))

	if res.StatusCode < 200 || res.StatusCode > 202 {
		return errors.Errorf("unexpected status code received: expected 200-202 but got %d", res.StatusCode)
	}

	var responseMsg rgisStatusResponse
	err = json.Unmarshal(responsePayload, &responseMsg)
	if err != nil {
		return errors.Wrap(err, "error unmarshaling rgis response")
	}

	if !responseMsg.Status {
		return errors.Errorf("unexpected rgis response status from payload: status=`%v` transfer_id=`%d`", responseMsg.Status, responseMsg.TransferID)
	}
	return nil
}
