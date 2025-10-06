package stab8493

import (
	"bytes"
	"log"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/devices/data"
	"urus.city/projects/hardware/devices/helpers"
)

// Data ...
type Data struct {
	Voltage              float32
	ChemicalOxygenDemand float32
	Turbidity            float32
	Nitrate              float32
	TotalOrganicCarbon   float32
}

var _ data.Data = (*Data)(nil)

// GetNormalizedChemicalOxygenDemand ...
func (d *Data) GetNormalizedChemicalOxygenDemand() float64 {
	return float64(d.ChemicalOxygenDemand)
}

// GetNormalizedTurbidity  ...
func (d *Data) GetNormalizedTurbidity() float64 {
	return float64(d.Turbidity)
}

// GetNormalizedNitrate ...
func (d *Data) GetNormalizedNitrate() float64 {
	return float64(d.Nitrate)
}

// GetNormalizedTotalOrganicCarbon ...
func (d *Data) GetNormalizedTotalOrganicCarbon() float64 {
	return float64(d.TotalOrganicCarbon)
}

// GetNormalizedVoltage ...
func (d *Data) GetNormalizedVoltage() float64 {
	return float64(d.Voltage)
}

// UnmarshalBinary ...
func (d *Data) UnmarshalBinary(data []byte) error {
	rdr := bytes.NewBuffer(data)
	res := Data{}

	if err := helpers.ReadFloat32(rdr, &res.Voltage); err != nil {
		return helpers.WrapErrWithEOF(err, "read voltage value")
	}

	if err := helpers.SkipBytes(rdr, 4); err != nil {
		return helpers.WrapErrWithEOF(err, "skip bytes")
	}

	if err := helpers.ReadFloat32(rdr, &res.ChemicalOxygenDemand); err != nil {
		return helpers.WrapErrWithEOF(err, "read COD value")
	}

	log.Println("cod", res.ChemicalOxygenDemand)
	if err := helpers.ReadFloat32(rdr, &res.Turbidity); err != nil {
		return helpers.WrapErrWithEOF(err, "read turbidity value")
	}

	if err := helpers.ReadFloat32(rdr, &res.Nitrate); err != nil {
		return helpers.WrapErrWithEOF(err, "read nitrate value")
	}

	if err := helpers.ReadFloat32(rdr, &res.TotalOrganicCarbon); err != nil {
		return helpers.WrapErrWithEOF(err, "read TOC value")
	}

	*d = res

	return nil
}

// MarshalBinary ...
func (d *Data) MarshalBinary() ([]byte, error) {
	wrtr := &bytes.Buffer{}

	if err := helpers.WriteFloat32(wrtr, d.Voltage); err != nil {
		return nil, errors.Wrap(err, "write TOC")
	}

	if err := helpers.WriteFloat32(wrtr, 0); err != nil {
		return nil, errors.Wrap(err, "write skip bytes")
	}

	if err := helpers.WriteFloat32(wrtr, d.ChemicalOxygenDemand); err != nil {
		return nil, errors.Wrap(err, "write COD")
	}

	if err := helpers.WriteFloat32(wrtr, d.Turbidity); err != nil {
		return nil, errors.Wrap(err, "write turbidity")
	}

	if err := helpers.WriteFloat32(wrtr, d.Nitrate); err != nil {
		return nil, errors.Wrap(err, "write nitrate")
	}

	if err := helpers.WriteFloat32(wrtr, d.TotalOrganicCarbon); err != nil {
		return nil, errors.Wrap(err, "write TOC")
	}

	return wrtr.Bytes(), nil
}
