package oxidemetricsreceiver

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDefaultConfig(t *testing.T) {
	cfg := createDefaultConfig().(*Config)

	require.Equal(t, []string{".*"}, cfg.MetricPatterns)
	require.Equal(t, 8, cfg.ScrapeConcurrency)
	require.False(t, cfg.TLS.InsecureSkipVerify, "InsecureSkipVerify should default to false")
	require.Equal(t, 600*time.Second, cfg.ClientConfig.Timeout)
}
