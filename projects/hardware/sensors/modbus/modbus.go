package modbus

import (
	"context"
	"io"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/common/checksums/crc16modbus"
)

// Modbus command codes
const (
	ReadCoilStatus         byte = 1
	ReadInputStatus        byte = 2
	ReadHoldingRegisters   byte = 3
	ReadInputRegisters     byte = 4
	WriteSingleCoil        byte = 5
	WriteMultipleCoils     byte = 15
	WriteMultipleRegisters byte = 16
)

// Client is a client to communicate with devices via modbus protocol
type Client interface {
	ReadInputStatus(ctx context.Context, serverID uint8, regOffset uint16, regCout uint16) ([]byte, error)
	ReadInputRegisters(ctx context.Context, serverID uint8, regOffset uint16, regCount uint16) ([]byte, error)
	ReadHoldingRegisters(ctx context.Context, serverID uint8, regOffset uint16, regCount uint16) ([]byte, error)
}

type client struct {
	port serial.Serial
}

// NewRTUClient creates a new RTU client
func NewRTUClient(port serial.Serial) Client {
	return &client{
		port: port,
	}
}

// ReadInputStatus reads data from input status registers
func (cli *client) ReadInputStatus(ctx context.Context, serverID uint8, regOffset uint16, regCout uint16) ([]byte, error) {
	return cli.read(ctx, ReadInputStatus, serverID, regOffset, regCout, 1)
}

// ReadInputRegisters read data from input registers
func (cli *client) ReadInputRegisters(ctx context.Context, serverID uint8, regOffset uint16, regCount uint16) ([]byte, error) {
	return cli.read(ctx, ReadInputRegisters, serverID, regOffset, regCount, 16)
}

// ReadHolodingRegisters read data from holding registers
func (cli *client) ReadHoldingRegisters(ctx context.Context, serverID uint8, regOffset uint16, regCount uint16) ([]byte, error) {
	return cli.read(ctx, ReadHoldingRegisters, serverID, regOffset, regCount, 16)
}

func (cli *client) read(ctx context.Context, op byte, serverID uint8, regOffset uint16, regCount uint16, regSizeBits uint16) ([]byte, error) {
	cmd := []byte{serverID, op, hi(regOffset), lo(regOffset), hi(regCount), lo(regCount)}

	cmd, err := crc16modbus.SignBytesLE(cmd)
	if err != nil {
		return nil, errors.Wrap(err, "failed to calculate checksum")
	}

	// buffer must hold data for requested number of registers*2 as one register
	// always contains 2 bytes of data, plus 3 bytes for response header + 2 bytes for crc
	regSizeBytes := regSizeBits/8 + regSizeBits%8
	res := make([]byte, regCount*regSizeBytes+3+2)
	bytesRead := 0

	err = cli.port.Transaction(ctx, func(rw io.ReadWriter) error {
		log.Tracef("writing: %#v", cmd)

		_, err := rw.Write(cmd)
		if err != nil {
			return errors.Wrap(err, "failed to write modbus command")
		}

		for bytesRead < len(res) {
			select {
			case <-ctx.Done():
				return errors.Wrap(ctx.Err(), "context canceled")
			default:
				n, err := rw.Read(res[bytesRead:])
				if err != nil {
					return errors.Wrap(err, "failed to read data")
				}
				log.Tracef("read chunk %d bytes: %#v", n, res[bytesRead:bytesRead+n])
				bytesRead += n
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	err = crc16modbus.VerifyTrailingBytesLE(res)
	if err != nil {
		return nil, errors.Wrap(err, "invalid crc")
	}

	return res[3 : len(res)-2], nil
}

func hi(data uint16) byte {
	return byte(data >> 8)
}

func lo(data uint16) byte {
	return byte(data)
}
