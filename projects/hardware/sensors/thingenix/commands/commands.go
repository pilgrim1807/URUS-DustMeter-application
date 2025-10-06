package commands

import (
	"context"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/sensors/thingenix"
	"urus.city/projects/hardware/sensors/thingenix/decoders/factory"
	"urus.city/projects/hardware/sensors/thingenix/sensors"
)

const lenInfoResponse = 12

var (
	// SensorInfoRequest is a request to get sensor info data
	SensorInfoRequest = []byte{0x4f, 0x00, 0x00}
	// SensorReadingsRequest is a request to get readings data from sensor
	SensorReadingsRequest = []byte{0x4f, 0x02, 0x00}
)

// GetSensorReadings retrieves readings data from thingenix sensor.
func GetSensorReadings(ctx context.Context, sensor *thingenix.Sensor, sensorID sensors.SensorID) (data.Values, error) {
	var readings data.Values

	decoder, err := factory.NewDecoder(sensorID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create data decoder")
	}

	raw, err := GetSensorReadingsRaw(ctx, sensor, decoder.RawResponseLength())
	if err != nil {
		return nil, errors.Wrap(err, "get data from device")
	}

	readings, err = decoder.Decode(raw)
	if err != nil {
		return nil, errors.Wrap(err, "failed to decode readings data")
	}

	return readings, nil
}

// GetSensorReadingsRaw retrieves raw readings data from thingenix sensor.
func GetSensorReadingsRaw(ctx context.Context, sensor *thingenix.Sensor, responseLength int) ([]byte, error) {
	var raw []byte

	err := sensor.RequestData(ctx, func(ctx context.Context, tx thingenix.Transaction) (err error) {
		err = tx.WriteRequest(ctx, SensorReadingsRequest)
		if err != nil {
			return errors.Wrap(err, "failed to write sensor data request")
		}

		raw, err = tx.ReadResponse(ctx, responseLength)
		if err != nil {
			return errors.Wrap(err, "failed to read sensor data response")
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return raw, nil
}

// GetSensorReadingsExt retrieves readings data from thingenix sensor using extended protocol.
func GetSensorReadingsExt(ctx context.Context, sensor *thingenix.Sensor) (data.Values, error) {
	var readings data.Values

	err := sensor.RequestData(ctx, func(ctx context.Context, tx thingenix.Transaction) (err error) {
		var raw []byte

		err = tx.WriteRequest(ctx, SensorInfoRequest)
		if err != nil {
			return errors.Wrap(err, "failed to write sensor info request")
		}

		raw, err = tx.ReadResponse(ctx, lenInfoResponse)
		if err != nil {
			return errors.Wrap(err, "failed to read sensor info response")
		}

		var sensorInfo sensors.SensorInfo
		err = sensorInfo.UnmarshalBinary(raw)
		if err != nil {
			return errors.Wrap(err, "failed to decode device info")
		}

		decoder, err := factory.NewDecoder(sensorInfo.SensorType)
		if err != nil {
			return errors.Wrap(err, "failed to create data decoder")
		}

		// NB: thingenix gas analyzers can't process request if they sent to fast
		// so after first command we need to sleep and only then send next command
		time.Sleep(1 * time.Second)

		err = tx.WriteRequest(ctx, SensorReadingsRequest)
		if err != nil {
			return errors.Wrap(err, "failed to write sensor data request")
		}

		log.Trace("reading response")
		raw, err = tx.ReadResponse(ctx, decoder.RawResponseLength())
		if err != nil {
			return errors.Wrap(err, "failed to read sensor data response")
		}

		readings, err = decoder.Decode(raw)
		if err != nil {
			return errors.Wrap(err, "failed to decode readings data")
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return readings, nil
}
