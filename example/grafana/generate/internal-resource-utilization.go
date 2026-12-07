package main

import (
	"github.com/grafana/grafana-foundation-sdk/go/bargauge"
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/cog/variants"
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/prometheus"
	"github.com/grafana/grafana-foundation-sdk/go/timeseries"
)

func InternalResourceUtilization() *dashboard.DashboardBuilder {
	return dashboard.NewDashboardBuilder("Internal resource utilization").Time("now-1h", "now").
		Uid("internal-resource-utilization").
		Title("Internal resource utilization").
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
		Variables([]cog.Builder[dashboard.VariableModel]{dashboard.NewQueryVariableBuilder("oxide_host").
			Name("oxide_host").
			Query(dashboard.StringOrMap{Map: map[string]interface{}{"qryType": 1, "query": "label_values(oxide_host)"}}).
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
			Current(dashboard.VariableOption{Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("")}, Value: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("")}}).
			Refresh(2).
			Sort(1).
			Definition("label_values(oxide_host)"),
			dashboard.NewQueryVariableBuilder("sled_serial").
				Name("sled_serial").
				Label("Sled").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"query": "label_values(sled_cpu:cpu_nsec_total{oxide_host=\"$oxide_host\"}, sled_serial)", "qryType": 1}}).
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
				Current(dashboard.VariableOption{Selected: cog.ToPtr[bool](true), Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("All")}, Value: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("$__all")}}).
				Multi(true).
				Refresh(2).
				Sort(1).
				IncludeAll(true).
				AllValue(".*").
				Definition("label_values(sled_cpu:cpu_nsec_total{oxide_host=\"$oxide_host\"}, sled_serial)")}).
		WithRow(dashboard.NewRowBuilder("Sled utilization").
			Title("Sled utilization").
			Id(5)).
		WithPanel(timeseries.NewPanelBuilder().
			Id(1).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
				EditorMode("code").
				Expr(`
					  1
					-
					    sum by (sled_serial) (
					      rate(
					        sled_cpu:cpu_nsec_total{oxide_host="$oxide_host",sled_serial=~"$sled_serial",state="idle"}[$__rate_interval]
					      )
					    )
					  /
					    sum by (sled_serial) (
					      rate(sled_cpu:cpu_nsec_total{oxide_host="$oxide_host",sled_serial=~"$sled_serial"}[$__rate_interval])
					    )
				`).
				LegendFormat("{{sled_serial}}").
				RefId("A")}).
			Title("CPU utilization by sled").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
			Height(8).
			Span(24).
			RepeatDirection("h").
			Unit("percentunit").
			Min(0).
			Max(1).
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
				HideZeros(true))).
		WithPanel(timeseries.NewPanelBuilder().
			Id(2).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
				EditorMode("code").
				Expr(`
					  1
					-
					    sum by (sled_serial, cpu_id) (
					      rate(
					        sled_cpu:cpu_nsec_total{oxide_host="$oxide_host",sled_serial=~"$sled_serial",state="idle"}[$__rate_interval]
					      )
					    )
					  /
					    sum by (sled_serial, cpu_id) (
					      rate(sled_cpu:cpu_nsec_total{oxide_host="$oxide_host",sled_serial=~"$sled_serial"}[$__rate_interval])
					    )
				`).
				LegendFormat("{{sled_serial}} cpu {{cpu_id}}").
				RefId("A")}).
			Title("CPU utilization by sled and CPU").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
			Height(8).
			Span(24).
			RepeatDirection("h").
			Unit("percentunit").
			Min(0).
			Max(1).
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
				HideZeros(true))).
		WithRow(dashboard.NewRowBuilder("Zone utilization").
			Title("Zone utilization").
			Id(6)).
		WithPanel(timeseries.NewPanelBuilder().
			Id(3).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
				EditorMode("code").
				Expr(`
					  sum by (zone_type) (
					    rate(
					      zone:cpu_nsec_total{oxide_host="$oxide_host",sled_serial=~"$sled_serial",state=~"sys|user",zone_type!=""}[$__rate_interval]
					    )
					  )
					/
					  1000000000
				`).
				LegendFormat("{{zone_type}}").
				RefId("A")}).
			Title("Zone CPU usage by zone type").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
			Height(8).
			RepeatDirection("h").
			Unit("suffix: cores").
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{dashboard.Threshold{Color: "green"}})).
			ColorScheme(dashboard.NewFieldColorBuilder().
				Mode("palette-classic-by-name")).
			Legend(common.NewVizLegendOptionsBuilder().
				DisplayMode("list").
				Placement("bottom").
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("multi").
				Sort("desc").
				HideZeros(true))).
		WithPanel(timeseries.NewPanelBuilder().
			Id(4).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
				EditorMode("code").
				Expr(`
					  topk(
					    20,
					    sum by (zone_name) (
					      rate(
					        zone:cpu_nsec_total{oxide_host="$oxide_host",sled_serial=~"$sled_serial",state=~"sys|user"}[$__rate_interval]
					      )
					    )
					  )
					/
					  1000000000
				`).
				LegendFormat("{{zone_name}}").
				RefId("A")}).
			Title("Top zone CPU usage by zone name").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
			Height(8).
			RepeatDirection("h").
			Unit("suffix: cores").
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{dashboard.Threshold{Color: "green"}})).
			ColorScheme(dashboard.NewFieldColorBuilder().
				Mode("palette-classic-by-name")).
			Legend(common.NewVizLegendOptionsBuilder().
				DisplayMode("list").
				Placement("bottom").
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("multi").
				Sort("desc").
				HideZeros(true))).
		WithPanel(timeseries.NewPanelBuilder().
			Id(13).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
				EditorMode("code").
				Expr(`
					  sum(
					    rate(
					      zone:cpu_nsec_total{oxide_host="$oxide_host",sled_serial=~"$sled_serial",state=~"sys|user",zone_type!="propolis-server"}[$__rate_interval]
					    )
					  )
					/
					  1000000000
				`).
				LegendFormat("control plane").
				RefId("A"),
				prometheus.NewDataqueryBuilder().
					Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
					EditorMode("code").
					Expr(`
						  sum(
						    rate(
						      zone:cpu_nsec_total{oxide_host="$oxide_host",sled_serial=~"$sled_serial",state=~"sys|user",zone_type="propolis-server"}[$__rate_interval]
						    )
						  )
						/
						  1000000000
					`).
					LegendFormat("user instances").
					RefId("B")}).
			Title("Control plane vs instance CPU").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
			Height(8).
			RepeatDirection("h").
			Unit("suffix: cores").
			Min(0).
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{dashboard.Threshold{Color: "green"}})).
			ColorScheme(dashboard.NewFieldColorBuilder().
				Mode("palette-classic-by-name")).
			Legend(common.NewVizLegendOptionsBuilder().
				DisplayMode("list").
				Placement("bottom").
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("multi").
				Sort("desc").
				HideZeros(true)).
			FillOpacity(35).
			Stacking(common.NewStackingConfigBuilder().
				Mode("normal"))).
		WithPanel(timeseries.NewPanelBuilder().
			Id(12).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
				EditorMode("code").
				Expr(`
					  sum by (zone_type) (
					    rate(
					      zone:cpu_nsec_total{oxide_host="$oxide_host",sled_serial=~"$sled_serial",state=~"sys|user",zone_name=~"oxz_.*",zone_type!="",zone_type!="propolis-server"}[$__rate_interval]
					    )
					  )
					/
					  1000000000
				`).
				LegendFormat("{{zone_type}}").
				RefId("A"),
				prometheus.NewDataqueryBuilder().
					Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
					EditorMode("code").
					Expr(`
						  sum(
						    rate(
						      zone:cpu_nsec_total{oxide_host="$oxide_host",sled_serial=~"$sled_serial",state=~"sys|user",zone_name="oxz_switch"}[$__rate_interval]
						    )
						  )
						/
						  1000000000
					`).
					LegendFormat("switch").
					RefId("B"),
				prometheus.NewDataqueryBuilder().
					Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
					EditorMode("code").
					Expr(`
						  sum(
						    rate(
						      zone:cpu_nsec_total{oxide_host="$oxide_host",sled_serial=~"$sled_serial",state=~"sys|user",zone_name="global"}[$__rate_interval]
						    )
						  )
						/
						  1000000000
					`).
					LegendFormat("global").
					RefId("C")}).
			Title("Control plane CPU by zone type").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
			Height(8).
			RepeatDirection("h").
			Unit("suffix: cores").
			Min(0).
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{dashboard.Threshold{Color: "green"}})).
			ColorScheme(dashboard.NewFieldColorBuilder().
				Mode("palette-classic-by-name")).
			Legend(common.NewVizLegendOptionsBuilder().
				DisplayMode("list").
				Placement("bottom").
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("multi").
				Sort("desc").
				HideZeros(true)).
			FillOpacity(35).
			Stacking(common.NewStackingConfigBuilder().
				Mode("normal"))).
		WithRow(dashboard.NewRowBuilder("Storage utilization").
			Title("Storage utilization").
			Id(7)).
		WithPanel(bargauge.NewPanelBuilder().
			Id(8).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
				EditorMode("code").
				Expr(`
					sort_desc(
					    sum by (sled_serial) (
					      zfs_pool:bytes_allocated{oxide_host="$oxide_host",sled_serial=~"$sled_serial"}
					    )
					  /
					    sum by (sled_serial) (zfs_pool:bytes_total{oxide_host="$oxide_host",sled_serial=~"$sled_serial"})
					)
				`).
				Instant().
				LegendFormat("{{sled_serial}}").
				RefId("A")}).
			Title("Pool allocated % by sled").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
			Height(10).
			RepeatDirection("h").
			Unit("percentunit").
			Min(0).
			Max(1).
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{dashboard.Threshold{Color: "green"}})).
			ColorScheme(dashboard.NewFieldColorBuilder().
				Mode("continuous-GrYlRd")).
			DisplayMode("basic").
			ValueMode("text").
			NamePlacement("auto").
			Sizing("auto").
			Legend(common.NewVizLegendOptionsBuilder().
				DisplayMode("").
				Placement("").
				ShowLegend(false)).
			ReduceOptions(common.NewReduceDataOptionsBuilder().
				Values(false).
				Calcs([]string{"lastNotNull"})).
			Text(common.NewVizTextDisplayOptionsBuilder().
				TitleSize(14).
				ValueSize(14)).
			MaxVizHeight(0).
			Orientation("horizontal")).
		WithPanel(bargauge.NewPanelBuilder().
			Id(9).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
				EditorMode("code").
				Expr(`
					sort_desc(
					  topk(
					    15,
					      zfs_pool:bytes_allocated{oxide_host="$oxide_host",sled_serial=~"$sled_serial"}
					    /
					      zfs_pool:bytes_total{oxide_host="$oxide_host",sled_serial=~"$sled_serial"}
					  )
					)
				`).
				Instant().
				LegendFormat("{{pool_name}}").
				RefId("A")}).
			Title("Top pools by allocated %").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
			Height(10).
			RepeatDirection("h").
			Unit("percentunit").
			Min(0).
			Max(1).
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{dashboard.Threshold{Color: "green"}})).
			ColorScheme(dashboard.NewFieldColorBuilder().
				Mode("continuous-GrYlRd")).
			DisplayMode("basic").
			ValueMode("text").
			NamePlacement("auto").
			Sizing("auto").
			Legend(common.NewVizLegendOptionsBuilder().
				DisplayMode("").
				Placement("").
				ShowLegend(false)).
			ReduceOptions(common.NewReduceDataOptionsBuilder().
				Values(false).
				Calcs([]string{"lastNotNull"})).
			Text(common.NewVizTextDisplayOptionsBuilder().
				TitleSize(14).
				ValueSize(14)).
			MaxVizHeight(0).
			Orientation("horizontal")).
		WithPanel(bargauge.NewPanelBuilder().
			Id(10).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
				EditorMode("code").
				Expr(`
					sort_desc(
					  topk(
					    15,
					    sum by (dataset_kind) (
					      zfs_dataset:bytes_used{dataset_kind!="",oxide_host="$oxide_host",sled_serial=~"$sled_serial"}
					    )
					  )
					)
				`).
				Instant().
				LegendFormat("{{dataset_kind}}").
				RefId("A")}).
			Title("Dataset usage by kind").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
			Height(10).
			RepeatDirection("h").
			Unit("bytes").
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{dashboard.Threshold{Color: "green"}})).
			ColorScheme(dashboard.NewFieldColorBuilder().
				Mode("continuous-GrYlRd")).
			DisplayMode("basic").
			ValueMode("text").
			NamePlacement("auto").
			ShowUnfilled(false).
			Sizing("auto").
			Legend(common.NewVizLegendOptionsBuilder().
				DisplayMode("").
				Placement("").
				ShowLegend(false)).
			ReduceOptions(common.NewReduceDataOptionsBuilder().
				Values(false).
				Calcs([]string{"lastNotNull"})).
			Text(common.NewVizTextDisplayOptionsBuilder().
				TitleSize(14).
				ValueSize(14)).
			MaxVizHeight(0).
			Orientation("horizontal")).
		WithPanel(bargauge.NewPanelBuilder().
			Id(11).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
				EditorMode("code").
				Expr(`
					sort_desc(
					  topk(
					    15,
					    zfs_dataset:bytes_used{dataset_kind!="",oxide_host="$oxide_host",sled_serial=~"$sled_serial"}
					  )
					)
				`).
				Instant().
				LegendFormat("{{dataset_name}}").
				RefId("A")}).
			Title("Top datasets by usage").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("prometheus")}).
			Height(10).
			RepeatDirection("h").
			Unit("bytes").
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{dashboard.Threshold{Color: "green"}})).
			ColorScheme(dashboard.NewFieldColorBuilder().
				Mode("continuous-GrYlRd")).
			DisplayMode("basic").
			ValueMode("text").
			NamePlacement("auto").
			ShowUnfilled(false).
			Sizing("auto").
			Legend(common.NewVizLegendOptionsBuilder().
				DisplayMode("").
				Placement("").
				ShowLegend(false)).
			ReduceOptions(common.NewReduceDataOptionsBuilder().
				Values(false).
				Calcs([]string{"lastNotNull"})).
			Text(common.NewVizTextDisplayOptionsBuilder().
				TitleSize(14).
				ValueSize(14)).
			MaxVizHeight(0).
			Orientation("horizontal"))
}
