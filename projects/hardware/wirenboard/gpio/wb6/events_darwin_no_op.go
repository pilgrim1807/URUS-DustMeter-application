//go:build darwin

package wb6

import (
	"context"
	"fmt"
)

type eventHandler struct{}

// NewEventHandler creates a new no-op macos event handler.
func NewEventHandler(ctx context.Context, provider any, pin int) (EventHandler, error) {
	return &eventHandler{}, nil
}

// Wait is a no-op on macos.
func (h *eventHandler) Wait(ctx context.Context) (int, error) {
	return 0, fmt.Errorf("Wait() is no-op on macos")
}
