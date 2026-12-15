package oxidemetricsreceiver

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/confmap"
)

func TestValidateConfig(t *testing.T) {
	for _, tc := range []struct {
		name    string
		cfg     Config
		wantErr string
	}{
		{
			name: "valid",
			cfg: Config{
				Token: "${env:OXIDE_TOKEN}",
			},
		},
		{
			name: "invalid regex",
			cfg: Config{
				Token: "${env:OXIDE_TOKEN}",
				MetricPatterns: []string{
					"?",
				},
			},
			wantErr: "invalid metric pattern",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cfg.Validate()
			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestUnmarshalConfig(t *testing.T) {
	for _, tc := range []struct {
		name    string
		raw     map[string]any
		check   func(t *testing.T, cfg *Config)
		wantErr string
	}{
		{
			name: "legacy keys",
			raw: map[string]any{
				"host":                 "https://legacy.example",
				"token":                "legacy-token",
				"insecure_skip_verify": true,
			},
			check: func(t *testing.T, cfg *Config) {
				require.Equal(t, "https://legacy.example", cfg.Host) //nolint:staticcheck // deprecated key
				require.Equal(t, "legacy-token", string(cfg.Token))
				require.True(t, cfg.InsecureSkipVerify) //nolint:staticcheck // deprecated key
			},
		},
		{
			name: "client config keys",
			raw: map[string]any{
				"endpoint": "https://rack.example",
				"auth":     map[string]any{"authenticator": "bearertokenauth/rack"},
				"tls":      map[string]any{"ca_file": "/etc/ca.pem"},
			},
			check: func(t *testing.T, cfg *Config) {
				require.Equal(t, "https://rack.example", cfg.Endpoint)
				require.True(t, cfg.Auth.HasValue())
				require.Equal(t, "bearertokenauth/rack", cfg.Auth.Get().AuthenticatorID.String())
				require.Equal(t, "/etc/ca.pem", cfg.TLS.CAFile)
			},
		},
		{
			name: "timeout sets both the scrape and HTTP client timeouts",
			raw:  map[string]any{"timeout": "30s"},
			check: func(t *testing.T, cfg *Config) {
				//nolint:staticcheck // Both embedded configs have a Timeout; name each explicitly.
				require.Equal(t, 30*time.Second, cfg.ControllerConfig.Timeout)
				require.Equal(t, 30*time.Second, cfg.ClientConfig.Timeout)
			},
		},
		{
			name:    "host and endpoint",
			raw:     map[string]any{"host": "https://a.example", "endpoint": "https://b.example"},
			wantErr: "host and endpoint are mutually exclusive",
		},
		{
			name: "token and auth",
			raw: map[string]any{
				"token": "test-token",
				"auth":  map[string]any{"authenticator": "bearertokenauth/rack"},
			},
			wantErr: "token and auth are mutually exclusive",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := createDefaultConfig().(*Config)
			require.NoError(t, confmap.NewFromStringMap(tc.raw).Unmarshal(cfg))

			err := confmap.Validate(cfg)
			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			tc.check(t, cfg)
		})
	}
}
