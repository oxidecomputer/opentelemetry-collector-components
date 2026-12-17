package oxidemetricsreceiver

import (
	"context"
	"time"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/consumer"
	"go.opentelemetry.io/collector/receiver"
	"go.opentelemetry.io/collector/scraper"
	"go.opentelemetry.io/collector/scraper/scraperhelper"

	"github.com/oxidecomputer/opentelemetry-collector-components/internal/oxideclient"
)

// NewFactory creates a new factory for the oxide metrics receiver.
func NewFactory() receiver.Factory {
	return receiver.NewFactory(
		component.MustNewType("oxide"),
		createDefaultConfig,
		receiver.WithMetrics(makeMetricsReceiver, component.StabilityLevelDevelopment),
	)
}

// createDefaultConfig creates the default configuration for the receiver.
func createDefaultConfig() component.Config {
	return &Config{
		ControllerConfig:      scraperhelper.NewDefaultControllerConfig(),
		Config:                oxideclient.NewDefaultConfig(),
		MetricPatterns:        []string{".*"},
		ScrapeConcurrency:     8,
		QueryMode:             QueryModeLast,
		QueryLookback:         5 * time.Minute,
		QueryOffset:           5 * time.Second,
		SchemaRefreshInterval: 5 * time.Minute,
	}
}

// makeMetricsReceiver creates a metrics receiver based on the provided config.
func makeMetricsReceiver(
	ctx context.Context,
	settings receiver.Settings,
	baseCfg component.Config,
	consumer consumer.Metrics,
) (receiver.Metrics, error) {
	rCfg := baseCfg.(*Config)

	r := newOxideScraper(rCfg, settings.TelemetrySettings)
	s, err := scraper.NewMetrics(
		r.Scrape,
		scraper.WithStart(r.Start),
		scraper.WithShutdown(r.Shutdown),
	)
	if err != nil {
		return nil, err
	}

	return scraperhelper.NewMetricsController(
		&rCfg.ControllerConfig,
		settings,
		consumer,
		scraperhelper.AddMetricsScraper(component.MustNewType("oxide"), s),
	)
}
