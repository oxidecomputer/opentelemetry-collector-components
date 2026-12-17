package oxideauditlogsreceiver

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

// NewFactory creates a new factory for the oxide audit logs receiver.
func NewFactory() receiver.Factory {
	return receiver.NewFactory(
		component.MustNewType("oxideauditlogs"),
		createDefaultConfig,
		receiver.WithLogs(makeLogsReceiver, component.StabilityLevelDevelopment),
	)
}

func createDefaultConfig() component.Config {
	return &Config{
		ControllerConfig: scraperhelper.NewDefaultControllerConfig(),
		Config:           oxideclient.NewDefaultConfig(),
		InitialLookback:  time.Hour,
		PageSize:         500,
	}
}

func makeLogsReceiver(
	_ context.Context,
	settings receiver.Settings,
	baseCfg component.Config,
	nextConsumer consumer.Logs,
) (receiver.Logs, error) {
	rCfg := baseCfg.(*Config)

	newClient := func(ctx context.Context, host component.Host) (auditLogClient, error) {
		return rCfg.NewClient(ctx, host, settings.TelemetrySettings)
	}
	s := newAuditLogScraper(rCfg, settings.TelemetrySettings, newClient)

	scraperFactory := scraper.NewFactory(
		component.MustNewType("oxideauditlogs"),
		func() component.Config { return &Config{} },
		scraper.WithLogs(
			func(
				_ context.Context,
				_ scraper.Settings,
				_ component.Config,
			) (scraper.Logs, error) {
				return scraper.NewLogs(s.Scrape, scraper.WithStart(s.Start))
			},
			component.StabilityLevelDevelopment,
		),
	)

	return scraperhelper.NewLogsController(
		&rCfg.ControllerConfig,
		settings,
		nextConsumer,
		scraperhelper.AddFactoryWithConfig(scraperFactory, rCfg),
	)
}
