package source

import (
	"urus.city/projects/hardware/engine/ext/debug"
	"urus.city/projects/hardware/engine/source"
)

type sourceCreatorImpl struct{}

func (sc *sourceCreatorImpl) NewDebugKeyboard() source.RunnableSource {
	return debug.NewKeyboardSource()
}
