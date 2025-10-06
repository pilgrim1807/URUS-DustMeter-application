package factory

import (
	"github.com/pkg/errors"

	"urus.city/projects/hardware/sensors/thingenix/decoders"
	"urus.city/projects/hardware/sensors/thingenix/decoders/anemometer"
	davisws "urus.city/projects/hardware/sensors/thingenix/decoders/davis/ws"
	"urus.city/projects/hardware/sensors/thingenix/decoders/dust"
	"urus.city/projects/hardware/sensors/thingenix/decoders/fourgas"
	"urus.city/projects/hardware/sensors/thingenix/decoders/gank4"
	"urus.city/projects/hardware/sensors/thingenix/decoders/hubinternal"
	"urus.city/projects/hardware/sensors/thingenix/decoders/onegas"
	"urus.city/projects/hardware/sensors/thingenix/decoders/trolex/airxd"
	"urus.city/projects/hardware/sensors/thingenix/sensors"
)

// NewDecoder creates new decoder for known thingenix sensors
func NewDecoder(impureID sensors.SensorID) (decoders.Decoder, error) {
	id, _ := splitMetaBits(impureID)

	switch id {
	case sensors.HubInternal:
		return hubinternal.NewDecoder(), nil
	case sensors.OneGas:
		return onegas.NewDecoder(), nil
	case sensors.OneGasExtended:
		return onegas.NewDecoderExt(), nil
	case sensors.FourGas:
		return fourgas.NewDecoder(), nil
	case sensors.FourGasExtended:
		return fourgas.NewDecoderExt(), nil
	case sensors.FourGasExtendedV2:
		return fourgas.NewDecoderExt2(), nil
	case sensors.AnemometerSensor:
		return anemometer.NewDecoder(), nil
	case sensors.Dust:
		return dust.NewDecoder(), nil
	case sensors.TrolexAirXD:
		return airxd.NewDecoder(), nil
	case sensors.DavisWS:
		return davisws.NewDecoder(), nil
	case sensors.Gank4Dust:
		return gank4.NewDecoder(), nil
	default:
		return nil, errors.Errorf("unknown device id: 0x%x", id)
	}
}

func splitMetaBits(id sensors.SensorID) (sensors.SensorID, uint8) {
	// Extracting the 4 most significant bits
	meta := (id >> 12) & 0b1111 // Shift right by 12 to get MSBs, then use bitwise AND with 0b1111 to mask the lower bits

	// Zero out the 4 most significant bits in the original integer
	id &= 0b0000111111111111 // Use bitwise AND with 0b0000111111111111 to zero out the MSBs

	return id, uint8(meta)
}
