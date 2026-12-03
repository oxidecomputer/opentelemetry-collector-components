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
		Tooltip(0).
		Timepicker(dashboard.NewTimePickerBuilder()).
		Version(1).
		Variables([]cog.Builder[dashboard.VariableModel]{dashboard.NewDatasourceVariableBuilder("datasource").
			Name("datasource").
			Type("loki").
			Current(dashboard.VariableOption{Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("Loki")}, Value: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("loki")}}),
			dashboard.NewQueryVariableBuilder("oxide_host").
				Name("oxide_host").
				Label("Host").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"type": 1, "label": "oxide_host", "stream": "{service_name=\"oxide\"}"}}).
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("loki"), Uid: cog.ToPtr[string]("${datasource}")}).
				Current(dashboard.VariableOption{Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("")}, Value: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("")}}).
				Refresh(2).
				Sort(1),
			dashboard.NewQueryVariableBuilder("operation_id").
				Name("operation_id").
				Label("Operation").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"label": "operation_id", "stream": "{service_name=\"oxide\", oxide_host=\"$oxide_host\"}", "type": 1}}).
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("loki"), Uid: cog.ToPtr[string]("${datasource}")}).
				Current(dashboard.VariableOption{Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("All")}, Value: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("$__all")}}).
				Multi(true).
				Refresh(2).
				Sort(1).
				IncludeAll(true).
				AllValue(".*"),
			dashboard.NewQueryVariableBuilder("actor_silo_user_id").
				Name("actor_silo_user_id").
				Label("User").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"label": "actor_silo_user_id", "stream": "{service_name=\"oxide\", oxide_host=\"$oxide_host\"}", "type": 1}}).
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("loki"), Uid: cog.ToPtr[string]("${datasource}")}).
				Current(dashboard.VariableOption{Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("All")}, Value: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("$__all")}}).
				Multi(true).
				Refresh(2).
				Sort(1).
				IncludeAll(true).
				AllValue(".*")}).
		Annotations([]cog.Builder[dashboard.AnnotationQuery]{dashboard.NewAnnotationQueryBuilder().
			Name("Annotations & Alerts").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("grafana"), Uid: cog.ToPtr[string]("-- Grafana --")}).
			Hide(true).
			IconColor("rgba(0, 211, 255, 1)").
			Type("dashboard").
			BuiltIn(1)}).
		Preload(false).
		WithPanel(timeseries.NewPanelBuilder().
			Id(4).
			Targets([]cog.Builder[variants.Dataquery]{loki.NewDataqueryBuilder().
				Expr("sum(count_over_time({service_name=\"oxide\", oxide_host=\"$oxide_host\", operation_id=~\"$operation_id\", actor_silo_user_id=~\"$actor_silo_user_id\"} | json [$__auto]))").
				LegendFormat("total").
				EditorMode("code").
				Instant(false).
				RefId("A").
				QueryType("range").
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("loki"), Uid: cog.ToPtr[string]("${datasource}")})}).
			Title("Log volume").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("loki"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 24, X: 0, Y: 0}).
			Height(8).
			Span(24).
			Interval("1m").
			Min(0).
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{dashboard.Threshold{Color: "green"}})).
			ColorScheme(dashboard.NewFieldColorBuilder().
				Mode("fixed").
				FixedColor("green")).
			Legend(common.NewVizLegendOptionsBuilder().
				DisplayMode("list").
				Placement("bottom").
				ShowLegend(false)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("single").
				Sort("none").
				HideZeros(false)).
			DrawStyle("bars").
			GradientMode("none").
			ThresholdsStyle(common.NewGraphThresholdsStyleConfigBuilder().
				Mode("off")).
			LineWidth(1).
			LineInterpolation("linear").
			FillOpacity(50).
			ShowPoints("never").
			PointSize(5).
			AxisPlacement("auto").
			AxisColorMode("text").
			ScaleDistribution(common.NewScaleDistributionConfigBuilder().
				Type("linear")).
			AxisCenteredZero(false).
			BarAlignment(0).
			BarWidthFactor(0.6).
			Stacking(common.NewStackingConfigBuilder().
				Mode("none").
				Group("A")).
			HideFrom(common.NewHideSeriesConfigBuilder().
				Tooltip(false).
				Legend(false).
				Viz(false)).
			InsertNulls(common.BoolOrFloat64{Bool: cog.ToPtr[bool](false)}).
			SpanNulls(common.BoolOrFloat64{Bool: cog.ToPtr[bool](false)}).
			AxisBorderShow(false)).
		WithPanel(logs.NewPanelBuilder().
			Id(1).
			Targets([]cog.Builder[variants.Dataquery]{loki.NewDataqueryBuilder().
				Expr("{service_name=\"oxide\", oxide_host=\"$oxide_host\", operation_id=~\"$operation_id\", actor_silo_user_id=~\"$actor_silo_user_id\"} | json").
				EditorMode("code").
				RefId("A").
				QueryType("range").
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("loki"), Uid: cog.ToPtr[string]("${datasource}")})}).
			Title("Audit logs").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("loki"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 24, X: 0, Y: 8}).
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
			Targets([]cog.Builder[variants.Dataquery]{loki.NewDataqueryBuilder().
				Expr("sum by (operation_id) (count_over_time({service_name=\"oxide\", oxide_host=\"$oxide_host\", operation_id=~\"$operation_id\", actor_silo_user_id=~\"$actor_silo_user_id\"} | json [$__auto]))").
				LegendFormat("{{operation_id}}").
				EditorMode("code").
				Instant(false).
				RefId("A").
				QueryType("range").
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("loki"), Uid: cog.ToPtr[string]("${datasource}")})}).
			Title("Log volume by operation").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("loki"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 12, X: 0, Y: 16}).
			Height(8).
			Interval("1m").
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{dashboard.Threshold{Value: cog.ToPtr[float64](0), Color: "green"},
					dashboard.Threshold{Value: cog.ToPtr[float64](80), Color: "red"}})).
			ColorScheme(dashboard.NewFieldColorBuilder().
				Mode("palette-classic")).
			Legend(common.NewVizLegendOptionsBuilder().
				DisplayMode("list").
				Placement("bottom").
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("single").
				Sort("none").
				HideZeros(false)).
			DrawStyle("line").
			GradientMode("none").
			ThresholdsStyle(common.NewGraphThresholdsStyleConfigBuilder().
				Mode("off")).
			LineWidth(1).
			LineInterpolation("linear").
			FillOpacity(0).
			ShowPoints("auto").
			PointSize(5).
			AxisPlacement("auto").
			AxisColorMode("text").
			ScaleDistribution(common.NewScaleDistributionConfigBuilder().
				Type("linear")).
			AxisCenteredZero(false).
			BarAlignment(0).
			BarWidthFactor(0.6).
			Stacking(common.NewStackingConfigBuilder().
				Mode("none").
				Group("A")).
			HideFrom(common.NewHideSeriesConfigBuilder().
				Tooltip(false).
				Legend(false).
				Viz(false)).
			InsertNulls(common.BoolOrFloat64{Bool: cog.ToPtr[bool](false)}).
			SpanNulls(common.BoolOrFloat64{Bool: cog.ToPtr[bool](false)}).
			AxisBorderShow(false)).
		WithPanel(timeseries.NewPanelBuilder().
			Id(3).
			Targets([]cog.Builder[variants.Dataquery]{loki.NewDataqueryBuilder().
				Expr("sum by (actor_silo_user_id) (count_over_time({service_name=\"oxide\", oxide_host=\"$oxide_host\", operation_id=~\"$operation_id\", actor_silo_user_id=~\"$actor_silo_user_id\"} [$__auto]))").
				LegendFormat("{{actor_silo_user_id}}").
				EditorMode("code").
				Instant(false).
				RefId("A").
				QueryType("range").
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("loki"), Uid: cog.ToPtr[string]("${datasource}")})}).
			Title("Log volume by user").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("loki"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 12, X: 12, Y: 16}).
			Height(8).
			Interval("1m").
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{dashboard.Threshold{Value: cog.ToPtr[float64](0), Color: "green"},
					dashboard.Threshold{Value: cog.ToPtr[float64](80), Color: "red"}})).
			ColorScheme(dashboard.NewFieldColorBuilder().
				Mode("palette-classic")).
			Legend(common.NewVizLegendOptionsBuilder().
				DisplayMode("list").
				Placement("bottom").
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("single").
				Sort("none").
				HideZeros(false)).
			DrawStyle("line").
			GradientMode("none").
			ThresholdsStyle(common.NewGraphThresholdsStyleConfigBuilder().
				Mode("off")).
			LineWidth(1).
			LineInterpolation("linear").
			FillOpacity(0).
			ShowPoints("auto").
			PointSize(5).
			AxisPlacement("auto").
			AxisColorMode("text").
			ScaleDistribution(common.NewScaleDistributionConfigBuilder().
				Type("linear")).
			AxisCenteredZero(false).
			BarAlignment(0).
			BarWidthFactor(0.6).
			Stacking(common.NewStackingConfigBuilder().
				Mode("none").
				Group("A")).
			HideFrom(common.NewHideSeriesConfigBuilder().
				Tooltip(false).
				Legend(false).
				Viz(false)).
			InsertNulls(common.BoolOrFloat64{Bool: cog.ToPtr[bool](false)}).
			SpanNulls(common.BoolOrFloat64{Bool: cog.ToPtr[bool](false)}).
			AxisBorderShow(false))
}
