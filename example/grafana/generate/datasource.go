package main

import (
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
)

// Datasource refs for panels, queries, and variables. Each resolves to the dashboard's
// `datasource` variable (see datasourceVariable), so the dashboard works whatever UID the
// datasource has in the user's Grafana.
var (
	promDatasource = common.DataSourceRef{
		Type: cog.ToPtr("prometheus"),
		Uid:  cog.ToPtr("${datasource}"),
	}
	lokiDatasource = common.DataSourceRef{
		Type: cog.ToPtr("loki"),
		Uid:  cog.ToPtr("${datasource}"),
	}
)

// datasourceVariable returns the `datasource` variable for a dashboard whose queries use the
// given datasource type (e.g. "prometheus"). It defaults to the datasource whose UID is the type
// name, as provisioned by datasources.yaml.
func datasourceVariable(kind, name string) *dashboard.DatasourceVariableBuilder {
	return dashboard.NewDatasourceVariableBuilder("datasource").
		Name("datasource").
		Type(kind).
		Current(dashboard.VariableOption{
			Text:  dashboard.StringOrArrayOfString{String: cog.ToPtr(name)},
			Value: dashboard.StringOrArrayOfString{String: cog.ToPtr(kind)},
		})
}
