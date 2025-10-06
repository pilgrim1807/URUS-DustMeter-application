package buzzer

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestBuzz(t *testing.T) {
	r := require.New(t)

	temp, err := os.MkdirTemp("", "")
	r.NoError(err)
	defer os.RemoveAll(temp)

	sysfsM := newMock()
	defer sysfsM.AssertExpectations(t)

	exportNode := filepath.Join(temp, "export")
	pwmNode := filepath.Join(temp, "pwm0")
	periodNode := filepath.Join(pwmNode, "period")
	dcNode := filepath.Join(pwmNode, "duty_cycle")
	enableNode := filepath.Join(pwmNode, "enable")

	// first run - duty_cycle is not set and should not be reset
	sysfsM.On("ReadValue", dcNode).Return("0\n", nil).Once()

	sysfsM.On("WriteValue", exportNode, "0").
		Run(func(_ mock.Arguments) {
			err := os.Mkdir(pwmNode, 0755)
			r.NoError(err)
		}).Return(nil).Once()
	sysfsM.On("WriteValue", periodNode, "250000").Return(nil).Once()
	sysfsM.On("WriteValue", dcNode, "125000").Return(nil).Once()
	sysfsM.On("WriteValue", enableNode, "1").Return(nil).Once()
	sysfsM.On("WriteValue", enableNode, "0").Return(nil).Once()

	buzzer := newWithSysfs(sysfsM, temp, 0)
	err = buzzer.Buzz(4000, time.Second)
	r.NoError(err)

	// consequent runs - duity_cycle was set previously and must me reset
	sysfsM.On("ReadValue", dcNode).Return("125000\n", nil).Once()
	sysfsM.On("WriteValue", dcNode, "0").Return(nil).Once()
	sysfsM.On("WriteValue", periodNode, "250000").Return(nil).Once()
	sysfsM.On("WriteValue", dcNode, "125000").Return(nil).Once()
	sysfsM.On("WriteValue", enableNode, "1").Return(nil).Once()
	sysfsM.On("WriteValue", enableNode, "0").Return(nil).Once()

	buzzer = newWithSysfs(sysfsM, temp, 0)
	err = buzzer.Buzz(4000, time.Second)
	r.NoError(err)
}
