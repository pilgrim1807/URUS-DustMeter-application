package xtra1206n

import (
	"context"
	"time"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/devices/epver/xtra1206n"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/sensors/modbus"
)

type driver struct {
	sensorAddress uint8
	client        modbus.Client
}

// New ...
func New(sensorAddress uint8, client modbus.Client) (source.PollableSource, error) {
	return &driver{
		sensorAddress: sensorAddress,
		client:        client,
	}, nil
}

// Poll ...
func (d *driver) Poll(ctx context.Context) (data.Values, error) {
	var (
		ratedData xtra1206n.RatedData
		rtData    xtra1206n.RTData
		rtStatus  xtra1206n.RTStatus
		rtStats   xtra1206n.RTStats
	)

	ctx, cancel := context.WithTimeout(ctx, 1000*time.Millisecond)
	defer cancel()

	// buffer to hold rated data 15 registers, 2 bytes each
	ratedDataBuffer := make([]byte, 15*2)

	regs, err := d.client.ReadInputRegisters(ctx, d.sensorAddress, 0x3000, 9)
	if err != nil {
		return nil, errors.Wrap(err, "read 9 input registers starting from 0x3000")
	}

	copy(ratedDataBuffer, regs)

	regs, err = d.client.ReadInputRegisters(ctx, d.sensorAddress, 0x300E, 1)
	if err != nil {
		return nil, errors.Wrap(err, "read 1 input registers at 0x300E")
	}

	// copy data in the 14 register
	copy(ratedDataBuffer[14*2:], regs)

	// buffer to hold realtime data 30 registers, 2 bytes each
	rtDataBuffer := make([]byte, 30*2)

	regs, err = d.client.ReadInputRegisters(ctx, d.sensorAddress, 0x3100, 19)
	if err != nil {
		return nil, errors.Wrap(err, "read 18 input registers starting from 0x3100")
	}

	copy(rtDataBuffer, regs)

	regs, err = d.client.ReadInputRegisters(ctx, d.sensorAddress, 0x311A, 2)
	if err != nil {
		return nil, errors.Wrap(err, "read 2 input registers starting from 0x311A")
	}

	// copy data in 26 and 27 registers
	copy(rtDataBuffer[26*2:], regs)

	regs, err = d.client.ReadInputRegisters(ctx, d.sensorAddress, 0x311D, 1)
	if err != nil {
		return nil, errors.Wrap(err, "read 18 input registers starting from 0x311D")
	}

	// copy data in last 29 register
	copy(rtDataBuffer[29*2:], regs)

	// buffer to hold real time status 2 registers, 2 bytes each
	rtStatusBuffer, err := d.client.ReadInputRegisters(ctx, d.sensorAddress, 0x3200, 2)
	if err != nil {
		return nil, errors.Wrap(err, "read 18 input registers starting from 0x311D")
	}

	// buffer to hold realtime statistics 31 register, 2 bytest each
	rtStatsBuffer, err := d.client.ReadInputRegisters(ctx, d.sensorAddress, 0x3300, 31)
	if err != nil {
		return nil, errors.Wrap(err, "read 31 input registers starting from 0x3300")
	}

	if err = ratedData.UnmarshalBinary(ratedDataBuffer); err != nil {
		return nil, errors.Wrap(err, "unmarshal rated data")
	}

	if err = rtData.UnmarshalBinary(rtDataBuffer); err != nil {
		return nil, errors.Wrap(err, "unmarshal realtime data")
	}

	if err = rtStatus.UnmarshalBinary(rtStatusBuffer); err != nil {
		return nil, errors.Wrap(err, "unmarshal realtime status")
	}

	if err = rtStats.UnmarshalBinary(rtStatsBuffer); err != nil {
		return nil, errors.Wrap(err, "unmarshal realtime stats")
	}

	return data.Values{
		ChannelRatedPVArrayVoltage:         ratedData.GetNormalizedPVArrayVoltage(),
		ChannelRatedPVArrayCurrent:         ratedData.GetNormalizedPVArrayCurrent(),
		ChannelRatedPVArrayPower:           ratedData.GetNormalizedPVArrayPower(),
		ChannelRatedBatteryVoltage:         ratedData.GetNormalizedBatteryVoltage(),
		ChannelRatedBatteryChargingCurrent: ratedData.GetNormalizedBatteryChargingCurrent(),
		ChannelRatedBatteryChargingPower:   ratedData.GetNormalizedBatteryChargingPower(),
		ChannelRatedChargingMode:           ratedData.GetNormalizedChargingMode(),
		ChannelRatedOutputLoadCurrent:      ratedData.GetNormalizedRatedOutputLoadCurrent(),
		ChannelRTInputVoltage:              rtData.GetNormalizedInputVoltage(),
		ChannelRTInputCurrent:              rtData.GetNormalizedInputCurrent(),
		ChannelRTInputPower:                rtData.GetNormalizedInputPower(),
		ChannelRTOutputVoltage:             rtData.GetNormalizedOutputVoltage(),
		ChannelRTOutputCurrent:             rtData.GetNormalizedOutputCurrent(),
		ChannelRTOutputPower:               rtData.GetNormalizedOutputPower(),
		ChannelRTDischargingOutputVoltage:  rtData.GetNormalizedDischargingOutputVoltage(),
		ChannelRTDischargingOutputCurrent:  rtData.GetNormalizedDischargingOutputCurrent(),
		ChannelRTDischargingOutputPower:    rtData.GetNormalizedDischargingOutputPower(),
		ChannelRTBatteryTemp:               rtData.GetNormalizedBatteryTemp(),
		ChannelRTCaseTemp:                  rtData.GetNormalizedCaseTemp(),
		ChannelRTHeatSinkTemp:              rtData.GetNormalizedHeatSinkTemp(),
		ChannelRTBatteryRemaingPercent:     rtData.GetNormalizedBatteryRemainingPercent(),
		ChannelRTBatteryTempRemoteSensor:   rtData.GetNormalizedBatteryTempRemoteSensor(),
		ChannelRTBatteryVoltage:            rtData.GetNormalizedBatteryVoltage(),
		ChannelBatteryStatus:               rtStatus.GetNormalizedBatteryStatus(),
		ChannelChargingEquipmentStatus:     rtStatus.GetNormalizedChargingEquipmentStatus(),
		ChannelStatsMaxInputVoltageDay:     rtStats.GetNormalizedMaxInputVoltageDay(),
		ChannelStatsMinInputVoltageDay:     rtStats.GetNormalizedMinInputVoltageDay(),
		ChannelStatsMaxBatteryVoltageDay:   rtStats.GetNormalizedMaxBatteryVoltageDay(),
		ChannelStatsMinBatteryVoltageDay:   rtStats.GetNormalizedMinBatteryVoltageDay(),
		ChannelStatsConsumedEnergyDay:      rtStats.GetNormalizedConsumedEnergyDay(),
		ChannelStatsConsumedEnergyMonth:    rtStats.GetNormalizedConsumedEnergyMonth(),
		ChannelStatsConsumedEnergyYear:     rtStats.GetNormalizedConsumedEnergyYear(),
		ChannelStatsConsumedEnergyTotal:    rtStats.GetNormalizedConsumedEnergyTotal(),
		ChannelStatsGeneratedEnergyDay:     rtStats.GetNormalizedGeneratedEnergyDay(),
		ChannelStatsGeneratedEnergyMonth:   rtStats.GetNormalizedGeneratedEnergyMonth(),
		ChannelStatsGeneratedEnergyYear:    rtStats.GetNormalizedGeneratedEnergyYear(),
		ChannelStatsGeneratedEnergyTotal:   rtStats.GetNormalizedGeneratedEnergyTotal(),
		ChannelStatsCarbonDioxideReduction: rtStats.GetNormalizedCarbonDioxideReduction(),
		ChannelStatsBatteryCurrent:         rtStats.GetNormalizedBatteryCurrent(),
		ChannelStatsBatteryTemp:            rtStats.GetNormalizedBatteryTemp(),
		ChannelStatsAmbientTemp:            rtStats.GetNormalizedAmbientTemp(),
	}, nil
}

func (d *driver) OutputChannels() []schema.Channel {
	return []schema.Channel{
		ChannelRatedPVArrayVoltage,
		ChannelRatedPVArrayCurrent,
		ChannelRatedPVArrayPower,
		ChannelRatedBatteryVoltage,
		ChannelRatedBatteryChargingCurrent,
		ChannelRatedBatteryChargingPower,
		ChannelRatedChargingMode,
		ChannelRatedOutputLoadCurrent,
		ChannelRTInputVoltage,
		ChannelRTInputCurrent,
		ChannelRTInputPower,
		ChannelRTOutputVoltage,
		ChannelRTOutputCurrent,
		ChannelRTOutputPower,
		ChannelRTDischargingOutputVoltage,
		ChannelRTDischargingOutputCurrent,
		ChannelRTDischargingOutputPower,
		ChannelRTBatteryTemp,
		ChannelRTCaseTemp,
		ChannelRTHeatSinkTemp,
		ChannelRTBatteryRemaingPercent,
		ChannelRTBatteryTempRemoteSensor,
		ChannelRTBatteryVoltage,
		ChannelBatteryStatus,
		ChannelChargingEquipmentStatus,
		ChannelStatsMaxInputVoltageDay,
		ChannelStatsMinInputVoltageDay,
		ChannelStatsMaxBatteryVoltageDay,
		ChannelStatsMinBatteryVoltageDay,
		ChannelStatsConsumedEnergyDay,
		ChannelStatsConsumedEnergyMonth,
		ChannelStatsConsumedEnergyYear,
		ChannelStatsConsumedEnergyTotal,
		ChannelStatsGeneratedEnergyDay,
		ChannelStatsGeneratedEnergyMonth,
		ChannelStatsGeneratedEnergyYear,
		ChannelStatsGeneratedEnergyTotal,
		ChannelStatsCarbonDioxideReduction,
		ChannelStatsBatteryCurrent,
		ChannelStatsBatteryTemp,
		ChannelStatsAmbientTemp,
	}
}
