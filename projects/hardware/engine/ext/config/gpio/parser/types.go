package parser

import "urus.city/projects/hardware/wirenboard/gpio"

type ioCreator interface {
	NewIO(chip string, offset int) gpio.IO
	NewFakeIO(chip string, offset int, fakeValueFilename string) gpio.IO
}
