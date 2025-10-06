package dustmon

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUnmarshal(t *testing.T) {
	r := require.New(t)

	// basic format
	input := []byte("ID=2431BA045AB35520 WT=0.227 PmMH=808 PrMH=812 PM2=0.1 PM9=1 TSPM=2 PmTempOut=3 PR2=11 PR9=12 TSPR=22 PrTempOut=2\n")

	var data Data

	err := data.UnmarshalBinary(input)
	r.NoError(err)

	r.Equal(Data{
		DeviceID:                     "2431BA045AB35520",
		DeviceUptime:                 0.227,
		MainSensorUptime:             808,
		ReserveSensorUptime:          812,
		PM25Primary:                  0.1,
		PM10Primary:                  1,
		PMTotalPrimary:               2,
		TemperatureErrorFlagsPrimary: 3,
		PM25Reserve:                  11,
		PM10Reserve:                  12,
		PMTotalReserve:               22,
		TemperatureErrorFlagsReserve: 2,
	}, data)

	// extended format
	input = []byte("ID=2431BA045AB35520 WT=0.033 T3=24.5 T4=24.6 T0=24.2 DevT=26.1 T1=24.3 T2=24.4 " +
		"ForceHeat=1 DevV=12.01 HeaterCur=100.0 PrCur=15 PmCur=23 PmMH=808 PrMH=812 PM1=10 " +
		"PM2=20 PM9=30 TSPM=40 PmTempOut=7 PR1=60 PR2=110 PR9=120 TSPR=150 PrTempOut=3 check_Fan=1")

	data = Data{}

	err = data.UnmarshalBinary(input)
	r.NoError(err)
	r.Equal(Data{
		DeviceID:                     "2431BA045AB35520",
		DeviceUptime:                 0.033,
		SensorTemperature0:           24.2,
		SensorTemperature1:           24.3,
		SensorTemperature2:           24.4,
		SensorTemperature3:           24.5,
		SensorTemperature4:           24.6,
		CPUTemperature:               26.1,
		HeaterFlags:                  1,
		Voltage:                      12.01,
		HeaterCurrent:                100,
		ReserveSensorCurrent:         15,
		MainSensorCurrent:            23,
		MainSensorUptime:             808,
		ReserveSensorUptime:          812,
		PM1Primary:                   10,
		PM25Primary:                  20,
		PM10Primary:                  30,
		PMTotalPrimary:               40,
		TemperatureErrorFlagsPrimary: 7,
		PM1Reserve:                   60,
		PM25Reserve:                  110,
		PM10Reserve:                  120,
		PMTotalReserve:               150,
		TemperatureErrorFlagsReserve: 3,
		FanErrorFlags:                1,
	}, data)
}

func TestMarshal(t *testing.T) {
	r := require.New(t)

	data := Data{
		DeviceID:                     "2431BA045AB35520",
		DeviceUptime:                 0.033,
		SensorTemperature0:           24.2,
		SensorTemperature1:           24.3,
		SensorTemperature2:           24.4,
		SensorTemperature3:           24.5,
		SensorTemperature4:           24.6,
		CPUTemperature:               26.1,
		HeaterFlags:                  1,
		Voltage:                      12.01,
		HeaterCurrent:                100,
		ReserveSensorCurrent:         15,
		MainSensorCurrent:            23,
		MainSensorUptime:             808,
		ReserveSensorUptime:          812,
		PM1Primary:                   10,
		PM25Primary:                  20,
		PM10Primary:                  30,
		PMTotalPrimary:               40,
		TemperatureErrorFlagsPrimary: 7,
		PM1Reserve:                   60,
		PM25Reserve:                  110,
		PM10Reserve:                  120,
		PMTotalReserve:               150,
		TemperatureErrorFlagsReserve: 3,
		FanErrorFlags:                1,
	}

	raw, err := data.MarshalBinary()
	r.NoError(err)
	r.Equal(
		"DevT=26.1 DevV=12.01 ForceHeat=1 HeaterCur=100 ID=2431BA045AB35520 "+
			"PM1=10 PM2=20 PM9=30 PR1=60 PR2=110 PR9=120 PmCur=23 PmMH=808 PmTempOut=7 "+
			"PrCur=15 PrMH=812 PrTempOut=3 T0=24.2 T1=24.3 T2=24.4 T3=24.5 T4=24.6 "+
			"TSPM=40 TSPR=150 WT=0.033 check_Fan=1",
		string(raw),
	)
}
