package parser

import "urus.city/projects/hardware/wirenboard/gpio"

type ioCreatorImpl struct{}

func (c *ioCreatorImpl) NewIO(chip string, offset int) gpio.IO {
	return gpio.NewIO(chip, offset)
}

func (c *ioCreatorImpl) NewFakeIO(chip string, offset int, fakeValueFilename string) gpio.IO {
	return gpio.NewFakeIO(chip, offset, fakeValueFilename)
}
