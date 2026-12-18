package main

import (
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/cog/variants"
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/logs"
	"github.com/grafana/grafana-foundation-sdk/go/loki"
	"github.com/grafana/grafana-foundation-sdk/go/timeseries"
)

func AuditLogs() *dashboard.DashboardBuilder {
	return dashboard.NewDashboardBuilder("Audit logs").Time("now-1h", "now").
		Uid("audit-logs").
		Title("Audit logs").
		Editable().
		Variables([]cog.Builder[dashboard.VariableModel]{
			datasourceVariable("loki", "Loki"),
			dashboard.NewQueryVariableBuilder("oxide_host").
				Name("oxide_host").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"label": "oxide_host", "stream": "{service_name=\"oxide\"}", "type": 1}}).
				Datasource(lokiDatasource).
				Refresh(2).
				Sort(1),
			dashboard.NewQueryVariableBuilder("operation_id").
				Name("operation_id").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"label": "operation_id", "stream": "{service_name=\"oxide\", oxide_host=\"$oxide_host\"}", "type": 1}}).
				Datasource(lokiDatasource).
				Current(dashboard.VariableOption{Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("All")}, Value: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("$__all")}}).
				Multi(true).
				Refresh(2).
				Sort(1).
				IncludeAll(true).
				AllValue(".*"),
			dashboard.NewQueryVariableBuilder("actor_silo_user_id").
				Name("actor_silo_user_id").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"label": "actor_silo_user_id", "stream": "{service_name=\"oxide\", oxide_host=\"$oxide_host\"}", "type": 1}}).
				Datasource(lokiDatasource).
				Current(dashboard.VariableOption{Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("All")}, Value: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("$__all")}}).
				Multi(true).
				Refresh(2).
				Sort(1).
				IncludeAll(true).
				AllValue(".*"),
		}).
		WithPanel(timeseries.NewPanelBuilder().
			Id(4).
			Targets([]cog.Builder[variants.Dataquery]{
				loki.NewDataqueryBuilder().
					Expr(`sum(rate({service_name="oxide", oxide_host="$oxide_host", operation_id=~"$operation_id", actor_silo_user_id=~"$actor_silo_user_id"} [$__auto]))`).
					LegendFormat("total").
					EditorMode("code").
					Instant(false).
					QueryType("range").
					Datasource(lokiDatasource),
			}).
			Title("Log volume").
			Datasource(lokiDatasource).
			Height(8).
			Span(24).
			Unit("count:entries/s").
			Interval("1m").
			Min(0).
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{{Color: "green"}})).
			ColorScheme(dashboard.NewFieldColorBuilder().
				Mode("fixed").
				FixedColor("green")).
			Legend(common.NewVizLegendOptionsBuilder().
				ShowLegend(false)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("single").
				Sort("none")).
			DrawStyle("bars").
			FillOpacity(50).
			ShowPoints("never")).
		WithPanel(logs.NewPanelBuilder().
			Id(1).
			Targets([]cog.Builder[variants.Dataquery]{
				loki.NewDataqueryBuilder().
					Expr(`{service_name="oxide", oxide_host="$oxide_host", operation_id=~"$operation_id", actor_silo_user_id=~"$actor_silo_user_id"}`).
					EditorMode("code").
					QueryType("range").
					Datasource(lokiDatasource),
			}).
			Title("Audit logs").
			Datasource(lokiDatasource).
			Height(8).
			Span(24).
			ShowLabels(false).
			ShowCommonLabels(false).
			ShowTime(true).
			ShowLogContextToggle(false).
			WrapLogMessage(false).
			PrettifyLogMessage(true).
			EnableLogDetails(true).
			SortOrder("Descending").
			DedupStrategy("none")).
		WithPanel(timeseries.NewPanelBuilder().
			Id(2).
			Targets([]cog.Builder[variants.Dataquery]{
				loki.NewDataqueryBuilder().
					Expr(`sum by (operation_id) (rate({service_name="oxide", oxide_host="$oxide_host", operation_id=~"$operation_id", actor_silo_user_id=~"$actor_silo_user_id"} [$__auto]))`).
					LegendFormat("{{operation_id}}").
					EditorMode("code").
					Instant(false).
					QueryType("range").
					Datasource(lokiDatasource),
			}).
			Title("Log volume by operation").
			Datasource(lokiDatasource).
			Height(8).
			Unit("count:entries/s").
			Interval("1m").
			Legend(common.NewVizLegendOptionsBuilder().
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("single").
				Sort("none"))).
		WithPanel(timeseries.NewPanelBuilder().
			Id(3).
			Targets([]cog.Builder[variants.Dataquery]{
				loki.NewDataqueryBuilder().
					Expr(`sum by (actor_silo_user_id) (rate({service_name="oxide", oxide_host="$oxide_host", operation_id=~"$operation_id", actor_silo_user_id=~"$actor_silo_user_id"} [$__auto]))`).
					LegendFormat("{{actor_silo_user_id}}").
					EditorMode("code").
					Instant(false).
					QueryType("range").
					Datasource(lokiDatasource),
			}).
			Title("Log volume by user").
			Datasource(lokiDatasource).
			Height(8).
			Unit("count:entries/s").
			Interval("1m").
			Legend(common.NewVizLegendOptionsBuilder().
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("single").
				Sort("none")))
}
