package main

import (
	"fmt"

	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/cog/variants"
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/heatmap"
	"github.com/grafana/grafana-foundation-sdk/go/prometheus"
	"github.com/grafana/grafana-foundation-sdk/go/timeseries"
)

func HttpMetrics() *dashboard.DashboardBuilder {
	builder := dashboard.NewDashboardBuilder("HTTP metrics").Time("now-1h", "now").
		Uid("http-metrics").
		Title("HTTP metrics").
		Editable().
		Variables([]cog.Builder[dashboard.VariableModel]{
			datasourceVariable("prometheus", "Prometheus"),
			dashboard.NewQueryVariableBuilder("oxide_host").
				Name("oxide_host").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"qryType": 1, "query": "label_values(oxide_host)"}}).
				Datasource(promDatasource).
				Refresh(2).
				Sort(1).
				Definition("label_values(oxide_host)"),
			dashboard.NewQueryVariableBuilder("id").
				Name("id").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"qryType": 1, "query": "label_values(http_service:request_latency_histogram_count{oxide_host=\"$oxide_host\"}, id)"}}).
				Datasource(promDatasource).
				Current(dashboard.VariableOption{Selected: cog.ToPtr[bool](true), Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("All")}, Value: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("$__all")}}).
				Multi(true).
				Refresh(2).
				Sort(1).
				IncludeAll(true).
				AllValue(".*").
				Definition("label_values(http_service:request_latency_histogram_count{oxide_host=\"$oxide_host\"}, id)"),
			dashboard.NewQueryVariableBuilder("operation_id").
				Name("operation_id").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"qryType": 1, "query": "label_values(http_service:request_latency_histogram_count{oxide_host=\"$oxide_host\"}, operation_id)"}}).
				Datasource(promDatasource).
				Current(dashboard.VariableOption{Selected: cog.ToPtr[bool](true), Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("All")}, Value: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("$__all")}}).
				Multi(true).
				Refresh(2).
				Sort(1).
				IncludeAll(true).
				AllValue(".*").
				Definition("label_values(http_service:request_latency_histogram_count{oxide_host=\"$oxide_host\"}, operation_id)"),
			dashboard.NewQueryVariableBuilder("status_code").
				Name("status_code").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"qryType": 1, "query": "label_values(http_service:request_latency_histogram_count{oxide_host=\"$oxide_host\"}, status_code)"}}).
				Datasource(promDatasource).
				Current(dashboard.VariableOption{Selected: cog.ToPtr[bool](true), Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("All")}, Value: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("$__all")}}).
				Multi(true).
				Refresh(2).
				Sort(3).
				IncludeAll(true).
				AllValue(".*").
				Definition("label_values(http_service:request_latency_histogram_count{oxide_host=\"$oxide_host\"}, status_code)"),
		})
	for i, service := range []string{"nexus-external", "nexus-internal", "management-gateway-service", "sled-agent"} {
		id := uint32(4 * i)
		builder = builder.
			WithRow(dashboard.NewRowBuilder(service).
				Title(service).
				Id(100 + uint32(i))).
			WithPanel(httpTimeseries(id+1, "Request rate", "reqps", fmt.Sprintf(`
				sum by (operation_id) (
				  rate(
				    http_service:request_latency_histogram_count{id=~"$id",name="%s",operation_id=~"$operation_id",oxide_host="$oxide_host",status_code=~"$status_code"}[$__rate_interval]
				  )
				)
			`, service))).
			WithPanel(httpTimeseries(id+2, "5xx error rate", "reqps", fmt.Sprintf(`
				sum by (operation_id) (
				  rate(
				    http_service:request_latency_histogram_count{id=~"$id",name="%s",operation_id=~"$operation_id",oxide_host="$oxide_host",status_code=~"5.."}[$__rate_interval]
				  )
				)
			`, service))).
			WithPanel(httpTimeseries(id+3, "Latency p90 (non-5xx)", "ns", fmt.Sprintf(`
				histogram_quantile(
				  0.9,
				  sum by (le, operation_id) (
				    rate(
				      http_service:request_latency_histogram_bucket{id=~"$id",name="%s",operation_id=~"$operation_id",oxide_host="$oxide_host",status_code=~"$status_code",status_code!~"5.."}[$__rate_interval]
				    )
				  )
				)
			`, service))).
			WithPanel(httpHeatmap(id+4, fmt.Sprintf(`
				sum by (le) (
				  rate(
				    http_service:request_latency_histogram_bucket{id=~"$id",name="%s",operation_id=~"$operation_id",oxide_host="$oxide_host",status_code=~"$status_code"}[$__rate_interval]
				  )
				)
			`, service)))
	}
	return builder
}

func httpTimeseries(id uint32, title, unit, expr string) *timeseries.PanelBuilder {
	return timeseries.NewPanelBuilder().
		Id(id).
		Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
			Datasource(promDatasource).
			EditorMode("code").
			Expr(expr).
			LegendFormat("{{operation_id}}")}).
		Title(title).
		Datasource(promDatasource).
		Height(8).
		Unit(unit).
		Thresholds(dashboard.NewThresholdsConfigBuilder().
			Mode("absolute").
			Steps([]dashboard.Threshold{{Color: "green"}})).
		Legend(common.NewVizLegendOptionsBuilder().
			ShowLegend(true)).
		Tooltip(common.NewVizTooltipOptionsBuilder().
			Mode("multi").
			Sort("desc").
			HideZeros(true))
}

func httpHeatmap(id uint32, expr string) *heatmap.PanelBuilder {
	return heatmap.NewPanelBuilder().
		Id(id).
		Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
			Datasource(promDatasource).
			EditorMode("code").
			Expr(expr).
			Format("heatmap").
			LegendFormat("{{le}}")}).
		Title("Latency heatmap").
		Datasource(promDatasource).
		Height(8).
		Thresholds(dashboard.NewThresholdsConfigBuilder().
			Mode("absolute").
			Steps([]dashboard.Threshold{{Color: "green"}})).
		ColorScheme(dashboard.NewFieldColorBuilder().
			Mode("scheme")).
		Color(heatmap.NewHeatmapColorOptionsBuilder().
			Mode("scheme").
			Scheme("Oranges").
			Exponent(0).
			Steps(64).
			Reverse(false)).
		ShowValue("").
		YAxis(heatmap.NewYAxisConfigBuilder().
			Unit("ns")).
		ShowLegend().
		Tooltip(heatmap.NewHeatmapTooltipBuilder().
			Mode("single")).
		ScaleDistribution(common.NewScaleDistributionConfigBuilder().
			Type("log").
			Log(10)).
		HideFrom(common.NewHideSeriesConfigBuilder().
			Tooltip(false).
			Legend(false).
			Viz(false))
}
