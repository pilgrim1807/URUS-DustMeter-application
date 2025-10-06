package xtra1206n

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRatedDataMarshalUnmarshal(t *testing.T) {
	var out RatedData

	r := require.New(t)

	data := []byte{
		0x17, 0x70, // PVArrayVoltage
		0x03, 0xe8, // PVArrayCurrent
		0x65, 0x90, // PVArrayPower LO
		0x00, 0x00, // PVArrayPower HI
		0x09, 0x60, // BatteryVoltage
		0x03, 0xe8, // BatteryChargingCurrent
		0x65, 0x90, // BatteryChargingPower LO
		0x00, 0x00, // BatteryChargingPower HI
		0x00, 0x02, // ChargingMode
		// padding
		0x00, 0x00,
		0x00, 0x00,
		0x00, 0x00,
		0x00, 0x00,
		0x00, 0x00,
		//
		0x03, 0xe8, // OutputLoadCurrent
	}

	err := out.UnmarshalBinary(data)
	r.NoError(err)
	r.Equal(RatedData{
		PVArrayVoltage:         6000,
		PVArrayCurrent:         1000,
		PVArrayPower:           26000,
		BatteryVoltage:         2400,
		BatteryChargingCurrent: 1000,
		BatteryChargingPower:   26000,
		ChargingMode:           2,
		OutputLoadCurrent:      1000,
	}, out)

	binOut, err := out.MarshalBinary()
	r.NoError(err)
	r.Equal(data, binOut)

	// truncated data
	cases := []struct {
		name       string
		truncateAt int
		expErr     string
	}{
		{
			name:       "PVArrayVoltage",
			truncateAt: 1,
			expErr:     "read PVArrayVoltage",
		},
		{
			name:       "PVArrayCurrent",
			truncateAt: 3,
			expErr:     "read PVArrayCurrent",
		},
		{
			name:       "PVArrayPower",
			truncateAt: 5,
			expErr:     "read PVArrayPower",
		},
		{
			name:       "BatteryVoltage",
			truncateAt: 9,
			expErr:     "read BatteryVoltage",
		},
		{
			name:       "BatteryChargingCurrent",
			truncateAt: 11,
			expErr:     "read BatteryChargingCurrent",
		},
		{
			name:       "BatteryChargingPower",
			truncateAt: 13,
			expErr:     "read BatteryChargingPower",
		},
		{
			name:       "ChargingMode",
			truncateAt: 17,
			expErr:     "read ChargingMode",
		},
		{
			name:       "skip bytes",
			truncateAt: 27,
			expErr:     "read skip bytes",
		},
		{
			name:       "OutputLoadCurrent",
			truncateAt: 29,
			expErr:     "read OutputLoadCurrent",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var rd RatedData

			r := require.New(t)
			err := rd.UnmarshalBinary(data[:tc.truncateAt])
			r.ErrorContains(err, tc.expErr)
		})
	}
}

func TestRTDataMarshalUnmarshal(t *testing.T) {
	var out RTData

	r := require.New(t)

	data := []byte{
		0x09, 0x60, // InputVoltage
		0x00, 0x64, // InputCurrent
		0x03, 0xe8, // InputPower LO
		0x00, 0x00, // InputPower HI
		0x05, 0x0b, // OutputVoltage
		0x00, 0xc8, // OutputCurrent
		0x03, 0xe8, // OutputPower LO
		0x00, 0x00, // OutputPower HI
		// padding
		0x00, 0x00,
		0x00, 0x00,
		0x00, 0x00,
		0x00, 0x00,
		//
		0x05, 0x0b, // DischargingOutputVoltage
		0x00, 0xc8, // DischargingOutputCurrent
		0x03, 0xe8, // DischargingOutputPower LO
		0x00, 0x00, // DischargingOutputPower HI
		0x00, 0x20, // BatteryTemp
		0x00, 0x25, // CaseTemp
		0x00, 0x30, // HeatSinkTemp

		// padding
		0x00, 0x00,
		0x00, 0x00,
		0x00, 0x00,
		0x00, 0x00,
		0x00, 0x00,
		0x00, 0x00,
		0x00, 0x00,
		//
		0x00, 0x64, // BatteryRemainingPercent
		0x00, 0x18, // BatteryTempRemoteSensor
		// padding
		0x00, 0x00,
		//
		0x0a, 0x42, // BatteryVoltage
	}

	err := out.UnmarshalBinary(data)
	r.NoError(err)
	r.Equal(RTData{
		InputVoltage:             2400,
		InputCurrent:             100,
		InputPower:               1000,
		OutputVoltage:            1291,
		OutputCurrent:            200,
		OutputPower:              1000,
		DischargingOutputVoltage: 1291,
		DischargingOutputCurrent: 200,
		DischargingOutputPower:   1000,
		BatteryTemp:              32,
		CaseTemp:                 37,
		HeatSinkTemp:             48,
		BatteryRemaingPercent:    100,
		BatteryTempRemoteSensor:  24,
		BatteryVoltage:           2626,
	}, out)

	binOut, err := out.MarshalBinary()
	r.NoError(err)
	r.Equal(data, binOut)

	cases := []struct {
		name       string
		truncateAt int
		expErr     string
	}{
		{
			name:       "InputVoltage",
			truncateAt: 1,
			expErr:     "read InputVoltage",
		},
		{
			name:       "InputCurrent",
			truncateAt: 3,
			expErr:     "read InputCurrent",
		},
		{
			name:       "InputPower",
			truncateAt: 7,
			expErr:     "read InputPower",
		},
		{
			name:       "OutputVoltage",
			truncateAt: 9,
			expErr:     "read OutputVoltage",
		},
		{
			name:       "OutputCurrent",
			truncateAt: 11,
			expErr:     "read OutputCurrent",
		},
		{
			name:       "OutputPower",
			truncateAt: 15,
			expErr:     "read OutputPower",
		},
		{
			name:       "padding for registers 0x08-0x0b",
			truncateAt: 23,
			expErr:     "skip bytes",
		},
		{
			name:       "DischargingOutputVoltage",
			truncateAt: 25,
			expErr:     "read DischargingOutputVoltage",
		},
		{
			name:       "DischargingOutputCurrent",
			truncateAt: 27,
			expErr:     "read DischargingOutputCurrent",
		},
		{
			name:       "DischargingOutputPower",
			truncateAt: 29,
			expErr:     "read DischargingOutputPower",
		},
		{
			name:       "BatteryTemp",
			truncateAt: 33,
			expErr:     "read BatteryTemp",
		},
		{
			name:       "CaseTemp",
			truncateAt: 35,
			expErr:     "read CaseTemp",
		},
		{
			name:       "HeatSinkTemp",
			truncateAt: 37,
			expErr:     "read HeatSinkTemp",
		},
		{
			name:       "padding for registers 0x013-0x19",
			truncateAt: 51,
			expErr:     "skip bytes",
		},
		{
			name:       "BatteryRemaingPercent",
			truncateAt: 53,
			expErr:     "read BatteryRemaingPercent",
		},
		{
			name:       "BatteryTempRemoteSensor",
			truncateAt: 55,
			expErr:     "read BatteryTempRemoteSensor",
		},
		{
			name:       "padding for register 0x1c",
			truncateAt: 57,
			expErr:     "skip bytes",
		},
		{
			name:       "BatteryVoltage",
			truncateAt: 59,
			expErr:     "read BatteryVoltage",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var rtd RTData

			r := require.New(t)
			err := rtd.UnmarshalBinary(data[:tc.truncateAt])
			r.ErrorContains(err, tc.expErr)
		})
	}
}

func TestRTStatusMarshalUnmarshal(t *testing.T) {
	var out RTStatus

	r := require.New(t)

	data := []byte{
		0x00, 0x01,
		0x00, 0x02,
	}

	err := out.UnmarshalBinary(data)
	r.NoError(err)
	r.Equal(RTStatus{
		BatteryStatus:           1,
		ChargingEquipmentStatus: 2,
	}, out)

	binOut, err := out.MarshalBinary()
	r.NoError(err)
	r.Equal(data, binOut)

	cases := []struct {
		name       string
		truncateAt int
		expErr     string
	}{

		{
			name:       "BatteryStatus",
			truncateAt: 1,
			expErr:     "read BatteryStatus",
		},
		{
			name:       "ChargingEquipmentStatus",
			truncateAt: 3,
			expErr:     "read ChargingEquipmentStatus",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var rts RTStatus

			r := require.New(t)
			err := rts.UnmarshalBinary(data[:tc.truncateAt])
			r.ErrorContains(err, tc.expErr)
		})
	}
}

func TestRTStatsMarshalUnmarshal(t *testing.T) {
	var out RTStats

	r := require.New(t)

	data := []byte{
		0x05, 0x00, // MaxInputVoltageDay
		0x05, 0x10, // MinInputVoltageDay
		0x05, 0x0d, // MaxBatteryVoltageDay
		0x05, 0x09, // MinBatteryVoltageDay
		0x01, 0x00, // ConsumedEnergyDay LO
		0x00, 0x00, // ConsumedEnergyDay HI
		0x02, 0x00, // ConsumedEnergyMonth LO
		0x00, 0x00, // ConsumedEnergyMonth HI
		0x03, 0x00, // ConsumedEnergyYear LO
		0x00, 0x00, // ConsumedEnergyYear HI
		0x04, 0x00, // ConsumedEnergyTotal LO
		0x00, 0x00, // ConsumedEnergyTotal HI
		0x01, 0x10, // GeneratedEnergyDay LO
		0x00, 0x00, // GeneratedEnergyDay HI
		0x02, 0x10, // GeneratedEnergyMonth LO
		0x00, 0x00, // GeneratedEnergyMonth HI
		0x03, 0x10, // GeneratedEnergyYear LO
		0x00, 0x00, // GeneratedEnergyYear HI
		0x04, 0x10, // GeneratedEnergyTotal LO
		0x00, 0x00, // GeneratedEnergyTotal HI
		0x00, 0x0a, // CarbonDioxideReduction LO
		0x00, 0x00, // CarbonDioxideReduction HI
		// padding
		0x00, 0x00,
		0x00, 0x00,
		0x00, 0x00,
		0x00, 0x00,
		// undocumented register, returns some unknown data
		// skipped in our implementation so here we are
		// loosing the value after unmarshal/marshal
		0x00, 0x00,
		//
		0x00, 0x64, // BatteryCurrent LO
		0x00, 0x00, // BatteryCurrent HI
		0x09, 0xc4, // BatteryTemp
		0x09, 0xc0, // AmbientTemp
	}

	err := out.UnmarshalBinary(data)
	r.NoError(err)
	r.Equal(RTStats{
		MaxInputVoltageDay:     1280,
		MinInputVoltageDay:     1296,
		MaxBatteryVoltageDay:   1293,
		MinBatteryVoltageDay:   1289,
		ConsumedEnergyDay:      256,
		ConsumedEnergyMonth:    512,
		ConsumedEnergyYear:     768,
		ConsumedEnergyTotal:    1024,
		GeneratedEnergyDay:     272,
		GeneratedEnergyMonth:   528,
		GeneratedEnergyYear:    784,
		GeneratedEnergyTotal:   1040,
		CarbonDioxideReduction: 10,
		BatteryCurrent:         100,
		BatteryTemp:            2500,
		AmbientTemp:            2496,
	}, out)

	binOut, err := out.MarshalBinary()
	r.NoError(err)
	r.Equal(data, binOut)

	cases := []struct {
		name       string
		truncateAt int
		expErr     string
	}{
		{
			name:       "MaxInputVoltageDay",
			truncateAt: 1,
			expErr:     "read MaxInputVoltageDay",
		},
		{
			name:       "MinInputVoltageDay",
			truncateAt: 3,
			expErr:     "read MinInputVoltageDay",
		},
		{
			name:       "MaxBatteryVoltageDay",
			truncateAt: 5,
			expErr:     "read MaxBatteryVoltageDay",
		},
		{
			name:       "MinBatteryVoltageDay",
			truncateAt: 7,
			expErr:     "read MinBatteryVoltageDay",
		},
		{
			name:       "ConsumedEnergyDay",
			truncateAt: 11,
			expErr:     "read ConsumedEnergyDay",
		},
		{
			name:       "ConsumedEnergyMonth",
			truncateAt: 15,
			expErr:     "read ConsumedEnergyMonth",
		},
		{
			name:       "ConsumedEnergyYear",
			truncateAt: 19,
			expErr:     "read ConsumedEnergyYear",
		},
		{
			name:       "ConsumedEnergyTotal",
			truncateAt: 23,
			expErr:     "read ConsumedEnergyTotal",
		},
		{
			name:       "GeneratedEnergyDay",
			truncateAt: 27,
			expErr:     "read GeneratedEnergyDay",
		},
		{
			name:       "GeneratedEnergyMonth",
			truncateAt: 31,
			expErr:     "read GeneratedEnergyMonth",
		},
		{
			name:       "GeneratedEnergyYear",
			truncateAt: 35,
			expErr:     "read GeneratedEnergyYear",
		},
		{
			name:       "GeneratedEnergyTotal",
			truncateAt: 39,
			expErr:     "read GeneratedEnergyTotal",
		},
		{
			name:       "CarbonDioxideReduction",
			truncateAt: 43,
			expErr:     "read CarbonDioxideReduction",
		},
		{
			name:       "skip bytes",
			truncateAt: 53,
			expErr:     "skip bytes",
		},
		{
			name:       "BatteryCurrent",
			truncateAt: 55,
			expErr:     "read BatteryCurrent",
		},
		{
			name:       "BatteryTemp",
			truncateAt: 59,
			expErr:     "read BatteryTemp",
		},
		{
			name:       "AmbientTemp",
			truncateAt: 61,
			expErr:     "read AmbientTemp",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var rts RTStats

			r := require.New(t)
			err := rts.UnmarshalBinary(data[:tc.truncateAt])
			r.ErrorContains(err, tc.expErr)
		})
	}
}
