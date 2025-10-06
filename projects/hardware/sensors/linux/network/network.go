package network

import (
	"context"
	"fmt"
	"os"
	"path"
	"strconv"
	"strings"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
)

const (
	defaultSourcePath = "/sys/class/net"
)

var _ source.PollableSource = (*networkStat)(nil)

type networkStat struct {
	sourcePath string
	iface      string
	metrics    []string
}

// New ...
func New(iface string) (source.PollableSource, error) {
	return newWithSourcePath(defaultSourcePath, iface)
}

func newWithSourcePath(sourcePath string, iface string) (source.PollableSource, error) {
	metrics, err := readMetrics(sourcePath, iface)
	if err != nil {
		return nil, errors.Wrap(err, "read metrics")
	}

	return &networkStat{
		sourcePath: sourcePath,
		iface:      iface,
		metrics:    metrics,
	}, nil
}

func (n *networkStat) Poll(ctx context.Context) (data.Values, error) {
	statsDir := path.Join(n.sourcePath, n.iface, "statistics")

	rds := data.Values{}

	for _, metric := range n.metrics {
		v, err := readFloat64Value(path.Join(statsDir, metric))
		if err != nil {
			return nil, errors.Wrapf(err, "read metric `%s` for interface `%s`", metric, n.iface)
		}
		channel := fmt.Sprintf("%s_%s", n.iface, metric)
		rds[channel] = v
	}

	return rds, nil
}

func (n *networkStat) OutputChannels() []schema.Channel {
	return lo.Map(n.metrics, func(metric string, _ int) string {
		return fmt.Sprintf("%s_%s", n.iface, metric)
	})
}

func readFloat64Value(path string) (float64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}

	return strconv.ParseFloat(strings.TrimSpace(string(data)), 64)
}

func readMetrics(sourcePath string, iface string) ([]schema.Channel, error) {
	statsDir := path.Join(sourcePath, iface, "statistics")

	metrics, err := os.ReadDir(statsDir)
	if err != nil {
		return nil, errors.Wrap(err, "read metrics")
	}

	var channels []schema.Channel

	for _, metric := range metrics {
		if metric.IsDir() {
			continue
		}
		channels = append(channels, metric.Name())
	}

	return channels, nil
}
