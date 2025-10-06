package xtra1206n

import (
	"context"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/devices/data"
	"urus.city/projects/hardware/devices/epver/xtra1206n"
	edata "urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/sensors/modbus"
)

func TestAll(t *testing.T) {
	r := require.New(t)
	ctx := context.Background()

	clientM := modbus.NewMock()
	defer clientM.AssertExpectations(t)

	ratedDataRegisters := xtra1206n.RatedData{
		PVArrayVoltage:         6000,
		PVArrayCurrent:         1000,
		PVArrayPower:           26000,
		BatteryVoltage:         2400,
		BatteryChargingCurrent: 1000,
		BatteryChargingPower:   26000,
		ChargingMode:           2,
		OutputLoadCurrent:      1000,
	}

	rtDataRegisters := xtra1206n.RTData{
		InputVoltage:             2400,
		InputCurrent:             100,
		InputPower:               1000,
		OutputVoltage:            1291,
		OutputCurrent:            200,
		OutputPower:              1000,
		DischargingOutputVoltage: 1291,
		DischargingOutputCurrent: 200,
		DischargingOutputPower:   1000,
		BatteryTemp:              3200,
		CaseTemp:                 3700,
		HeatSinkTemp:             4800,
		BatteryRemaingPercent:    100,
		BatteryTempRemoteSensor:  2400,
		BatteryVoltage:           2626,
	}

	rtStatusRegisters := xtra1206n.RTStatus{
		BatteryStatus:           1,
		ChargingEquipmentStatus: 2,
	}

	rtStatsRegisters := xtra1206n.RTStats{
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
	}

	expOut := edata.Values{
		ChannelRatedPVArrayVoltage:         60,
		ChannelRatedPVArrayCurrent:         1000,
		ChannelRatedPVArrayPower:           26000,
		ChannelRatedBatteryVoltage:         24,
		ChannelRatedBatteryChargingCurrent: 1000,
		ChannelRatedBatteryChargingPower:   26000,
		ChannelRatedChargingMode:           2,
		ChannelRatedOutputLoadCurrent:      1000,
		ChannelRTInputVoltage:              24,
		ChannelRTInputCurrent:              100,
		ChannelRTInputPower:                1000,
		ChannelRTOutputVoltage:             12.91,
		ChannelRTOutputCurrent:             200,
		ChannelRTOutputPower:               1000,
		ChannelRTDischargingOutputVoltage:  12.91,
		ChannelRTDischargingOutputCurrent:  200,
		ChannelRTDischargingOutputPower:    1000,
		ChannelRTBatteryTemp:               32,
		ChannelRTCaseTemp:                  37,
		ChannelRTHeatSinkTemp:              48,
		ChannelRTBatteryRemaingPercent:     100,
		ChannelRTBatteryTempRemoteSensor:   24,
		ChannelRTBatteryVoltage:            26.26,
		ChannelBatteryStatus:               1,
		ChannelChargingEquipmentStatus:     2,
		ChannelStatsMaxInputVoltageDay:     12.80,
		ChannelStatsMinInputVoltageDay:     12.96,
		ChannelStatsMaxBatteryVoltageDay:   12.93,
		ChannelStatsMinBatteryVoltageDay:   12.89,
		ChannelStatsConsumedEnergyDay:      256,
		ChannelStatsConsumedEnergyMonth:    512,
		ChannelStatsConsumedEnergyYear:     768,
		ChannelStatsConsumedEnergyTotal:    1024,
		ChannelStatsGeneratedEnergyDay:     272,
		ChannelStatsGeneratedEnergyMonth:   528,
		ChannelStatsGeneratedEnergyYear:    784,
		ChannelStatsGeneratedEnergyTotal:   1040,
		ChannelStatsCarbonDioxideReduction: 10,
		ChannelStatsBatteryCurrent:         100,
		ChannelStatsBatteryTemp:            25.00,
		ChannelStatsAmbientTemp:            24.96,
	}

	setupClientMock(clientM, 0x3000, 0, 9, &ratedDataRegisters)
	setupClientMock(clientM, 0x300e, 0x0e, 1, &ratedDataRegisters)
	setupClientMock(clientM, 0x3100, 0, 19, &rtDataRegisters)
	setupClientMock(clientM, 0x311a, 0x1a, 2, &rtDataRegisters)
	setupClientMock(clientM, 0x311d, 0x1d, 1, &rtDataRegisters)
	setupClientMock(clientM, 0x3200, 0, 2, &rtStatusRegisters)
	setupClientMock(clientM, 0x3300, 0, 31, &rtStatsRegisters)

	drv, err := New(1, clientM)
	r.NoError(err)

	out, err := drv.Poll(ctx)
	r.NoError(err)
	r.Equal(expOut, out)
}

func setupClientMock(m *modbus.Mock, startRegister uint16, dataOffset uint16, registerCount uint16, d data.Data) {
	raw := lo.Must(d.MarshalBinary())
	respDataStart := dataOffset * 2
	respDataEnd := respDataStart + registerCount*2

	m.On("ReadInputRegisters", uint8(1), startRegister, registerCount).
		Return(raw[respDataStart:respDataEnd], nil).Once()
}
