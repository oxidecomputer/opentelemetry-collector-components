package oxideauditlogsreceiver

import (
	"time"

	"go.opentelemetry.io/collector/scraper/scraperhelper"

	"github.com/oxidecomputer/opentelemetry-collector-components/internal/oxideclient"
)

type Config struct {
	scraperhelper.ControllerConfig `mapstructure:",squash"`

	// Config configures the Oxide API client: endpoint, auth, TLS, and other HTTP client
	// settings. The host and token are read from the environment by default.
	oxideclient.Config `mapstructure:",squash"`

	// InitialLookback configures how far back to query on the first scrape.
	InitialLookback time.Duration `mapstructure:"initial_lookback"`

	// CursorPath is an optional file path for persisting the pagination cursor
	// across restarts. If empty, the cursor is only held in memory and the
	// receiver falls back to InitialLookback on restart.
	CursorPath string `mapstructure:"cursor_path"`

	// PageSize controls the number of audit log entries fetched per API request.
	PageSize int `mapstructure:"page_size"`
}

func (cfg *Config) Validate() error {
	return nil
}
