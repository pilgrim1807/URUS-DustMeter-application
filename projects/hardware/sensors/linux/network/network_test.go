package network

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestNetworkSensor(t *testing.T) {
	r := require.New(t)

	sensor, err := newWithSourcePath("testdata/net", "usb0")
	r.NoError(err)

	rds, err := sensor.Poll(context.Background())
	r.NoError(err)
	r.Equal(data.Values{
		"usb0_collisions":          0,
		"usb0_multicast":           0,
		"usb0_rx_bytes":            99196760,
		"usb0_rx_compressed":       0,
		"usb0_rx_crc_errors":       0,
		"usb0_rx_dropped":          0,
		"usb0_rx_errors":           0,
		"usb0_rx_fifo_errors":      0,
		"usb0_rx_frame_errors":     0,
		"usb0_rx_length_errors":    0,
		"usb0_rx_missed_errors":    0,
		"usb0_rx_nohandler":        0,
		"usb0_rx_over_errors":      0,
		"usb0_rx_packets":          342881,
		"usb0_tx_aborted_errors":   0,
		"usb0_tx_bytes":            64638020,
		"usb0_tx_carrier_errors":   0,
		"usb0_tx_compressed":       0,
		"usb0_tx_dropped":          0,
		"usb0_tx_errors":           0,
		"usb0_tx_fifo_errors":      0,
		"usb0_tx_heartbeat_errors": 0,
		"usb0_tx_packets":          324951,
		"usb0_tx_window_errors":    0,
	}, rds)

	r.Equal([]schema.Channel{
		"usb0_collisions",
		"usb0_multicast",
		"usb0_rx_bytes",
		"usb0_rx_compressed",
		"usb0_rx_crc_errors",
		"usb0_rx_dropped",
		"usb0_rx_errors",
		"usb0_rx_fifo_errors",
		"usb0_rx_frame_errors",
		"usb0_rx_length_errors",
		"usb0_rx_missed_errors",
		"usb0_rx_nohandler",
		"usb0_rx_over_errors",
		"usb0_rx_packets",
		"usb0_tx_aborted_errors",
		"usb0_tx_bytes",
		"usb0_tx_carrier_errors",
		"usb0_tx_compressed",
		"usb0_tx_dropped",
		"usb0_tx_errors",
		"usb0_tx_fifo_errors",
		"usb0_tx_heartbeat_errors",
		"usb0_tx_packets",
		"usb0_tx_window_errors",
	}, sensor.OutputChannels())
}
