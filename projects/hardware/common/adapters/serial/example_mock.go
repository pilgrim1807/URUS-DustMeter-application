package serial

import (
	"context"
	"errors"
	"fmt"
	"io"
)

// ExampleMockUsageRead ...
func ExampleMockUsageRead() {
	ctx := context.Background()
	m := NewMock()

	m.On("Read").Return([]byte{0x1, 0x2}, nil).Once()

	var buf = make([]byte, 8)
	n, err := m.Read(ctx, buf)

	fmt.Printf("Bytes read: %v\n", n)
	fmt.Printf("Read bytes: %v\n", buf)
	fmt.Printf("Error: %v\n", err)
	// Output: Bytes read: 2
	// Read bytes: [1 2 0 0 0 0 0 0]
	// Error: <nil>
}

// ExampleMockUsageWrite ...
func ExampleMockUsageWrite() {
	ctx := context.Background()
	m := NewMock()

	m.On("Write", []byte{0x1, 0x2}).Return(nil).Once()

	n, err := m.Write(ctx, []byte{0x1, 0x2})
	fmt.Printf("Bytes written: %v\n", n)
	fmt.Printf("Error: %v", err)
	// Output: Bytes written: 2
	// Error: <nil>
}

// ExampleMockUsageTransaction ...
func ExampleMockUsageTransaction() {
	ctx := context.Background()
	m := NewMock()
	rwm := NewTransactionReadWriterMock()

	m.On("Transaction").Return(rwm, nil).Once()

	rwm.On("Write", []byte{0x1, 0x2}).Return(nil).Once()
	rwm.On("Read").Return([]byte{0x3, 0x4, 0x5, 0x6}, nil).Once()

	var buf = make([]byte, 8)
	err := m.Transaction(ctx, func(rw io.ReadWriter) error {
		n, err := rw.Write([]byte{0x1, 0x2})
		if err != nil {
			return err
		}

		if n != 2 {
			return errors.New("error writing data: expected 2 but got something else")
		}

		n, err = rw.Read(buf)
		if err != nil {
			return err
		}

		if n != 4 {
			return errors.New("error reading data: expected 4 but got something else")
		}
		return nil
	})
	fmt.Printf("Error: %v\n", err)
	fmt.Printf("Bytes received: %#v\n", buf)
	// Output: Error: <nil>
	// Bytes received: []byte{0x3, 0x4, 0x5, 0x6, 0x0, 0x0, 0x0, 0x0}
}
