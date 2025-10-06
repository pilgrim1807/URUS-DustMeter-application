package fourgas

import gt "urus.city/projects/hardware/devices/thingenix/common/gas_type"

// GasReading ...
type GasReading interface {
	GetGasType() gt.GasType
	GetValueNormalized() float64
	GetCurrentNormalized() float64
	GetValueMgM3Normalized() float64
}

// GasReadingV1 ...
type GasReadingV1 struct {
	GasType      gt.GasType
	ValueRaw     uint32
	CurrentRaw   int32
	ValueMgM3Raw uint32
}

var _ GasReading = (*GasReadingV1)(nil)

// GetGasType returns gas type
func (gr *GasReadingV1) GetGasType() gt.GasType {
	return gr.GasType
}

// GetValueNormalized returns normalized concentration in PPM
func (gr *GasReadingV1) GetValueNormalized() float64 {
	return float64(gr.ValueRaw) / 100.0
}

// GetCurrentNormalized returns normalized current value in nA
func (gr *GasReadingV1) GetCurrentNormalized() float64 {
	return float64(gr.CurrentRaw) / 100.0
}

// GetValueMgM3Normalized returns normalized concentration in mg/m3
func (gr *GasReadingV1) GetValueMgM3Normalized() float64 {
	return float64(gr.ValueMgM3Raw) / 100.0
}

type GasReadingV2 struct {
	GasType      gt.GasType
	ValueRaw     float32
	CurrentRaw   float32
	ValueMgM3Raw float32
}

var _ GasReading = (*GasReadingV2)(nil)

// GetGasType returns gas type
func (gr *GasReadingV2) GetGasType() gt.GasType {
	return gr.GasType
}

// GetValueNormalized returns normalized concentration in PPM
func (gr *GasReadingV2) GetValueNormalized() float64 {
	return float64(gr.ValueRaw)
}

// GetCurrentNormalized returns normalized current value in nA
func (gr *GasReadingV2) GetCurrentNormalized() float64 {
	return float64(gr.CurrentRaw)
}

// GetValueMgM3Normalized returns normalized concentration in mg/m3
func (gr *GasReadingV2) GetValueMgM3Normalized() float64 {
	return float64(gr.ValueMgM3Raw)
}
