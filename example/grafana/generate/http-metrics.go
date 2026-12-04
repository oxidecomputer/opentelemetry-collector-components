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
		Timepicker(dashboard.NewTimePickerBuilder().
			RefreshIntervals([]string{"5s",
				"10s",
				"30s",
				"1m",
				"5m",
				"15m",
				"30m",
				"1h",
				"2h",
				"1d"})).
		Variables([]cog.Builder[dashboard.VariableModel]{dashboard.NewDatasourceVariableBuilder("datasource").
			Name("datasource").
			Type("prometheus").
			Current(dashboard.VariableOption{Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("Prometheus")}, Value: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("prometheus")}}),
			dashboard.NewQueryVariableBuilder("oxide_host").
				Name("oxide_host").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"qryType": 1, "query": "label_values(oxide_host)"}}).
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				Current(dashboard.VariableOption{Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("")}, Value: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("")}}).
				Refresh(2).
				Sort(1).
				Definition("label_values(oxide_host)"),
			dashboard.NewQueryVariableBuilder("id").
				Name("id").
				Label("Instance").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"qryType": 1, "query": "label_values(http_service:request_latency_histogram_count{oxide_host=\"$oxide_host\"}, id)"}}).
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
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
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				Current(dashboard.VariableOption{Selected: cog.ToPtr[bool](true), Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("All")}, Value: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("$__all")}}).
				Multi(true).
				Refresh(2).
				Sort(1).
				IncludeAll(true).
				AllValue(".*").
				Definition("label_values(http_service:request_latency_histogram_count{oxide_host=\"$oxide_host\"}, operation_id)"),
			dashboard.NewQueryVariableBuilder("status_code").
				Name("status_code").
				Label("Status Code").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"qryType": 1, "query": "label_values(http_service:request_latency_histogram_count{oxide_host=\"$oxide_host\"}, status_code)"}}).
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				Current(dashboard.VariableOption{Selected: cog.ToPtr[bool](true), Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("All")}, Value: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("$__all")}}).
				Multi(true).
				Refresh(2).
				Sort(3).
				IncludeAll(true).
				AllValue(".*").
				Definition("label_values(http_service:request_latency_histogram_count{oxide_host=\"$oxide_host\"}, status_code)")}).
		Annotations([]cog.Builder[dashboard.AnnotationQuery]{dashboard.NewAnnotationQueryBuilder().
			Name("Annotations & Alerts").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("grafana"), Uid: cog.ToPtr[string]("-- Grafana --")}).
			Hide(true).
			IconColor("rgba(0, 211, 255, 1)").
			Type("dashboard").
			BuiltIn(1)}).
		Preload(false)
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
				      http_service:request_latency_histogram_bucket{id=~"$id",name="%s",operation_id=~"$operation_id",oxide_host="$oxide_host",status_code=~"$status_code"}[$__rate_interval]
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
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			EditorMode("code").
			Expr(expr).
			LegendFormat("{{operation_id}}").
			RefId("A")}).
		Title(title).
		Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
		Height(8).
		RepeatDirection("h").
		Unit(unit).
		Thresholds(dashboard.NewThresholdsConfigBuilder().
			Mode("absolute").
			Steps([]dashboard.Threshold{dashboard.Threshold{Color: "green"}})).
		Legend(common.NewVizLegendOptionsBuilder().
			DisplayMode("list").
			Placement("bottom").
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
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			EditorMode("code").
			Expr(expr).
			Format("heatmap").
			LegendFormat("{{le}}").
			RefId("A")}).
		Title("Latency heatmap").
		Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
		Height(8).
		RepeatDirection("h").
		Thresholds(dashboard.NewThresholdsConfigBuilder().
			Mode("absolute").
			Steps([]dashboard.Threshold{dashboard.Threshold{Color: "green"}})).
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
