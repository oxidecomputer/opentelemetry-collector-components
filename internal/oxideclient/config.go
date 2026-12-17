package oxideclient

import (
	"context"
	"errors"
	"time"

	"github.com/oxidecomputer/oxide.go/oxide"
	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/config/confighttp"
	"go.opentelemetry.io/collector/config/configopaque"
)

const defaultTimeout = 600 * time.Second

type Config struct {
	confighttp.ClientConfig `mapstructure:",squash"`

	// Host is the Oxide API host URL.
	//
	// Deprecated: [v0.9.0] Use endpoint.
	Host string `mapstructure:"host"`

	// Token is the Oxide API token. Mutually exclusive with [confighttp.ClientConfig.Auth].
	Token configopaque.String `mapstructure:"token"`

	// InsecureSkipVerify skips TLS certificate verification when connecting to the Oxide API.
	//
	// Deprecated: [v0.9.0] Use tls.insecure_skip_verify.
	InsecureSkipVerify bool `mapstructure:"insecure_skip_verify"`
}

func NewDefaultConfig() Config {
	clientConfig := confighttp.NewDefaultClientConfig()
	clientConfig.Timeout = defaultTimeout
	return Config{ClientConfig: clientConfig}
}

func (cfg *Config) Validate() error {
	var errs []error
	if cfg.Host != "" && cfg.Endpoint != "" {
		errs = append(errs, errors.New("host and endpoint are mutually exclusive"))
	}
	if cfg.Token != "" && cfg.Auth.HasValue() {
		errs = append(errs, errors.New("token and auth are mutually exclusive"))
	}
	return errors.Join(errs...)
}

func (cfg *Config) endpoint() string {
	if cfg.Endpoint != "" {
		return cfg.Endpoint
	}
	return cfg.Host
}

func (cfg *Config) NewClient(
	ctx context.Context,
	host component.Host,
	settings component.TelemetrySettings,
) (*oxide.Client, error) {
	if cfg.Host != "" {
		settings.Logger.Warn("`host` is deprecated; use `endpoint`")
	}

	clientConfig := cfg.ClientConfig
	if cfg.InsecureSkipVerify {
		settings.Logger.Warn("`insecure_skip_verify` is deprecated; use `tls.insecure_skip_verify`")
		clientConfig.TLS.InsecureSkipVerify = true
	}

	httpClient, err := clientConfig.ToClient(ctx, host.GetExtensions(), settings)
	if err != nil {
		return nil, err
	}

	opts := []oxide.ClientOption{oxide.WithHTTPClient(httpClient)}
	if endpoint := cfg.endpoint(); endpoint != "" {
		opts = append(opts, oxide.WithHost(endpoint))
	}
	if cfg.Token != "" {
		opts = append(opts, oxide.WithToken(string(cfg.Token)))
	}

	return oxide.NewClient(opts...)
}
