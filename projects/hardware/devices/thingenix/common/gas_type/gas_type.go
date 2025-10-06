package gas_type

import (
	"errors"
	"fmt"
)

// GasType ...
type GasType uint8

const (
	// GasTypeNoSensor ...
	GasTypeNoSensor GasType = 0
	// GasTypeCO ...
	GasTypeCO GasType = 1
	// GasTypeNO2 ...
	GasTypeNO2 GasType = 2
	// GasTypeSO2 ...
	GasTypeSO2 GasType = 3
	// GasTypeO3 ...
	GasTypeO3 GasType = 4
	// GasTypeCH2O ...
	GasTypeCH2O GasType = 5
	// GasTypeH2S ...
	GasTypeH2S GasType = 6
	// GasTypeNO ...
	GasTypeNO GasType = 7
	// GasTypeHCl ...
	GasTypeHCl GasType = 8
	// GasTypeNH3 ...
	GasTypeNH3 = 9
	// GasTypeCO2 ...
	GasTypeCO2 = 10
	// GasTypeCH4 ...
	GasTypeCH4 = 11
	// GasTypeHF ...
	GasTypeHF = 12
	// GasTypeCl2 ...
	GasTypeCl2 = 13
)

// GasTypeDescription ...
var GasTypeDescription = map[GasType]string{
	GasTypeNoSensor: "NoSensor",
	GasTypeCO:       "CO",
	GasTypeNO2:      "NO2",
	GasTypeSO2:      "SO2",
	GasTypeO3:       "O3",
	GasTypeCH2O:     "CH2O",
	GasTypeH2S:      "H2S",
	GasTypeNO:       "NO",
	GasTypeHCl:      "HCL",
	GasTypeNH3:      "NH3",
	GasTypeCO2:      "CO2",
	GasTypeCH4:      "CH4",
	GasTypeHF:       "HF",
	GasTypeCl2:      "CL2",
}

// MolarMasses ...
var MolarMasses = map[GasType]float64{
	GasTypeCO:   28.01,
	GasTypeNO2:  46.0055,
	GasTypeSO2:  64.066,
	GasTypeO3:   48,
	GasTypeCH2O: 30.031,
	GasTypeH2S:  34.1,
	GasTypeNO:   30.01,
	GasTypeHCl:  36.458,
	GasTypeNH3:  17.031,
	GasTypeCO2:  44.01,
	GasTypeCH4:  16.04,
	GasTypeHF:   20.01,
	GasTypeCl2:  35.453,
}

// String ...
func (gt GasType) String() string {
	desc, ok := GasTypeDescription[gt]
	if !ok {
		return fmt.Sprintf("unknown(%d)", gt)
	}
	return desc
}

// PpmToMgM3 ...
func PpmToMgM3(ppm, molarMass, pressure, temperature float64) (float64, error) {
	if temperature == -273 {
		return 0, errors.New("unexpected temperature is about to cause division by zero")
	}

	return ppm * molarMass * pressure / (273 + temperature) * 1.20281 * 1e-4, nil
}
