package main

import (
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/cog/variants"
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/prometheus"
	"github.com/grafana/grafana-foundation-sdk/go/timeseries"
)

func ResourceUtilization() *dashboard.DashboardBuilder {
	return dashboard.NewDashboardBuilder("Resource utilization").Time("now-1h", "now").
		Uid("resource-utilization").
		Title("Resource utilization").
		Editable().
		Tooltip(0).
		Timepicker(dashboard.NewTimePickerBuilder()).
		Version(29).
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
			dashboard.NewQueryVariableBuilder("silo_name").
				Name("silo_name").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"qryType": 1, "query": "label_values(virtual_machine:check_total,silo_name)", "refId": "PrometheusVariableQueryEditor-VariableQuery"}}).
				Current(dashboard.VariableOption{Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("All")}, Value: dashboard.StringOrArrayOfString{ArrayOfString: []string{"$__all"}}}).
				Multi(true).
				Refresh(1).
				IncludeAll(true).
				AllValue(".*").
				Definition("label_values(virtual_machine:check_total,silo_name)"),
			dashboard.NewQueryVariableBuilder("project_name").
				Name("project_name").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"qryType": 1, "query": "label_values(virtual_machine:check_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\"},project_name)", "refId": "PrometheusVariableQueryEditor-VariableQuery"}}).
				Current(dashboard.VariableOption{Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("All")}, Value: dashboard.StringOrArrayOfString{ArrayOfString: []string{"$__all"}}}).
				Multi(true).
				Refresh(1).
				IncludeAll(true).
				AllValue(".*").
				Definition("label_values(virtual_machine:check_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\"},project_name)"),
			dashboard.NewQueryVariableBuilder("instance_id").
				Name("instance_id").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"qryType": 1, "query": "label_values(virtual_machine:check_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\"},instance_id)", "refId": "PrometheusVariableQueryEditor-VariableQuery"}}).
				Current(dashboard.VariableOption{Text: dashboard.StringOrArrayOfString{ArrayOfString: []string{"All"}}, Value: dashboard.StringOrArrayOfString{ArrayOfString: []string{"$__all"}}}).
				Multi(true).
				Refresh(1).
				IncludeAll(true).
				AllValue(".*").
				Definition("label_values(virtual_machine:check_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\"},instance_id)")}).
		Annotations([]cog.Builder[dashboard.AnnotationQuery]{dashboard.NewAnnotationQueryBuilder().
			Name("Annotations & Alerts").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("grafana"), Uid: cog.ToPtr[string]("-- Grafana --")}).
			Hide(true).
			IconColor("rgba(0, 211, 255, 1)").
			Type("dashboard").
			BuiltIn(1)}).
		Preload(false).
		WithRow(dashboard.NewRowBuilder("CPU").
			Title("CPU").
			GridPos(dashboard.GridPos{H: 1, W: 24, X: 0, Y: 0}).
			Id(5)).
		WithPanel(timeseries.NewPanelBuilder().
			Id(1).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr("1 - (sum by (oxide_host, silo_name) (rate(virtual_machine:vcpu_usage_total{state=\"idle\", oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\", instance_id=~\"$instance_id\"}[5m])) / sum by (oxide_host, silo_name) (rate(virtual_machine:vcpu_usage_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\", instance_id=~\"$instance_id\"}[5m])))").
				LegendFormat("__auto").
				RefId("A")}).
			Title("CPU % use by silo").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 12, X: 0, Y: 1}).
			Height(8).
			Unit("percentunit").
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{dashboard.Threshold{Color: "green"},
					dashboard.Threshold{Value: cog.ToPtr[float64](0.8), Color: "red"}})).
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
			Id(2).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr("1 - (sum by (oxide_host, silo_name, project_name, instance_id) (rate(virtual_machine:vcpu_usage_total{state=\"idle\", oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\", instance_id=~\"$instance_id\"}[5m])) / sum by (oxide_host, silo_name, project_name, instance_id) (rate(virtual_machine:vcpu_usage_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\", instance_id=~\"$instance_id\"}[5m])))").
				LegendFormat("__auto").
				RefId("A")}).
			Title("Top CPU % use by instance").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 12, X: 12, Y: 1}).
			Height(8).
			Unit("percentunit").
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{dashboard.Threshold{Color: "green"},
					dashboard.Threshold{Value: cog.ToPtr[float64](0.8), Color: "red"}})).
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
		WithRow(dashboard.NewRowBuilder("Disk").
			Collapsed(true).
			Title("Disk").
			GridPos(dashboard.GridPos{H: 1, W: 24, X: 0, Y: 9}).
			Id(15)).
		WithPanel(timeseries.NewPanelBuilder().
			Id(16).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr("sum by (oxide_host, silo_name) (rate(virtual_disk:reads_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\", attached_instance_id=~\"$instance_id\"}[5m]))").
				LegendFormat("__auto").
				RefId("A")}).
			Title("Disk reads by silo").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 12, X: 0, Y: 10}).
			Height(8).
			Unit("rps").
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
			Id(17).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr("sum by (oxide_host, silo_name, attached_instance_id) (rate(virtual_disk:reads_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\", attached_instance_id=~\"$instance_id\"}[5m]))").
				LegendFormat("__auto").
				RefId("A")}).
			Title("Disk reads by instance").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 12, X: 12, Y: 10}).
			Height(8).
			Unit("rps").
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
			Id(18).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr("sum by (oxide_host, silo_name) (rate(virtual_disk:writes_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\", attached_instance_id=~\"$instance_id\"}[5m]))").
				LegendFormat("__auto").
				RefId("A")}).
			Title("Disk writes by silo").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 12, X: 0, Y: 18}).
			Height(8).
			Unit("wps").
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
			Id(19).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr("sum by (oxide_host, silo_name, attached_instance_id) (rate(virtual_disk:writes_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\", attached_instance_id=~\"$instance_id\"}[5m]))").
				LegendFormat("__auto").
				RefId("A")}).
			Title("Disk writes by instance").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 12, X: 12, Y: 18}).
			Height(8).
			Unit("wps").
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
			Id(20).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr("sum by (oxide_host, silo_name) (rate(virtual_disk:flushes_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\", attached_instance_id=~\"$instance_id\"}[5m]))").
				LegendFormat("__auto").
				RefId("A")}).
			Title("Disk flushes by silo").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 12, X: 0, Y: 26}).
			Height(8).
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
			Id(21).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr("sum by (oxide_host, silo_name, attached_instance_id) (rate(virtual_disk:flushes_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\", attached_instance_id=~\"$instance_id\"}[5m]))").
				LegendFormat("__auto").
				RefId("A")}).
			Title("Disk flushes by instance").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 12, X: 12, Y: 26}).
			Height(8).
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
		WithRow(dashboard.NewRowBuilder("Network").
			Collapsed(true).
			Title("Network").
			GridPos(dashboard.GridPos{H: 1, W: 24, X: 0, Y: 34}).
			Id(6)).
		WithPanel(timeseries.NewPanelBuilder().
			Id(3).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr("sum by (oxide_host, silo_name) (rate(instance_network_interface:bytes_sent_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\", instance_id=~\"$instance_id\"}[5m]))").
				LegendFormat("__auto").
				RefId("A")}).
			Title("Bytes sent by silo").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 12, X: 0, Y: 35}).
			Height(8).
			Unit("decbytes").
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
			Id(4).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr("sum by (oxide_host, silo_name, instance_id) (rate(instance_network_interface:bytes_sent_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\", instance_id=~\"$instance_id\"}[5m]))").
				LegendFormat("__auto").
				RefId("A")}).
			Title("Bytes sent by instance").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 12, X: 12, Y: 35}).
			Height(8).
			Unit("decbytes").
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
			Id(7).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr("sum by (oxide_host, silo_name) (rate(instance_network_interface:bytes_received_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\", instance_id=~\"$instance_id\"}[5m]))").
				LegendFormat("__auto").
				RefId("A")}).
			Title("Bytes received by silo").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 12, X: 0, Y: 43}).
			Height(8).
			Unit("decbytes").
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
			Id(8).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr("sum by (oxide_host, silo_name, instance_id) (rate(instance_network_interface:bytes_received_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\", instance_id=~\"$instance_id\"}[5m]))").
				LegendFormat("__auto").
				RefId("A")}).
			Title("Bytes received by instance").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 12, X: 12, Y: 43}).
			Height(8).
			Unit("decbytes").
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
			Id(9).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr("sum by (oxide_host, silo_name) (rate(instance_network_interface:packets_sent_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\", instance_id=~\"$instance_id\"}[5m]))").
				LegendFormat("__auto").
				RefId("A")}).
			Title("Packets sent by silo").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 12, X: 0, Y: 51}).
			Height(8).
			Unit("pps").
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
			Id(10).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr("sum by (oxide_host, silo_name, instance_id) (rate(instance_network_interface:packets_sent_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\", instance_id=~\"$instance_id\"}[5m]))").
				LegendFormat("__auto").
				RefId("A")}).
			Title("Packets sent by instance").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 12, X: 12, Y: 51}).
			Height(8).
			Unit("pps").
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
			Id(11).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr("sum by (oxide_host, silo_name) (rate(instance_network_interface:packets_received_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\", instance_id=~\"$instance_id\"}[5m]))").
				LegendFormat("__auto").
				RefId("A")}).
			Title("Packets received by silo").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 12, X: 0, Y: 59}).
			Height(8).
			Unit("pps").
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
			Id(12).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr("sum by (oxide_host, silo_name, instance_id) (rate(instance_network_interface:packets_received_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\", instance_id=~\"$instance_id\"}[5m]))").
				LegendFormat("__auto").
				RefId("A")}).
			Title("Packets received by instance").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 12, X: 12, Y: 59}).
			Height(8).
			Unit("pps").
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
			Id(13).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr("sum by (oxide_host, silo_name) (rate(instance_network_interface:packets_dropped_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\", instance_id=~\"$instance_id\"}[5m]))").
				LegendFormat("__auto").
				RefId("A")}).
			Title("Packets dropped by silo").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 12, X: 0, Y: 67}).
			Height(8).
			Unit("pps").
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
			Id(14).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr("sum by (oxide_host, silo_name, instance_id) (rate(instance_network_interface:packets_dropped_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\", instance_id=~\"$instance_id\"}[5m]))").
				LegendFormat("__auto").
				RefId("A")}).
			Title("Packets dropped by instance").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			GridPos(dashboard.GridPos{H: 8, W: 12, X: 12, Y: 67}).
			Height(8).
			Unit("pps").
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
