package factory

import (
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/sensors/thingenix/sensors"
)

func TestSplitMetaBits(t *testing.T) {
	r := require.New(t)

	// FourGasExtended = 0x0094 (in binary=0b0000000010010100)

	// pure
	var fourgasIDpure sensors.SensorID = 0b0000000010010100

	pure, meta := splitMetaBits(fourgasIDpure)

	r.Equal(uint8(0), meta)
	r.Equal(sensors.SensorID(0x0094), pure)

	// impure (some cruft in the 4 most siginficant bits)
	//                                       ....
	var fourgasIDimpure sensors.SensorID = 0b1011000010010100

	pure, meta = splitMetaBits(fourgasIDimpure)

	r.Equal(uint8(0b1011), meta)
	r.Equal(sensors.SensorID(0x0094), pure)
}
