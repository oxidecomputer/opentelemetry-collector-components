package main

import (
	"github.com/grafana/grafana-foundation-sdk/go/bargauge"
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/cog/variants"
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/prometheus"
	"github.com/grafana/grafana-foundation-sdk/go/table"
	"github.com/grafana/grafana-foundation-sdk/go/timeseries"
)

func QuotaUtilization() *dashboard.DashboardBuilder {
	return dashboard.NewDashboardBuilder("Quota utilization").Time("now-6h", "now").
		Uid("quota-utilization").
		Title("Quota utilization").
		Editable().
		Tooltip(1).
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
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"qryType": 1, "query": "label_values(silo_quota:cpu_capacity, oxide_host)"}}).
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				Current(dashboard.VariableOption{Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("")}, Value: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("")}}).
				Refresh(2).
				Sort(1).
				Definition("label_values(silo_quota:cpu_capacity, oxide_host)"),
			dashboard.NewQueryVariableBuilder("silo_name").
				Name("silo_name").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"qryType": 1, "query": "label_values(silo_quota:cpu_capacity{oxide_host=\"$oxide_host\"}, silo_name)"}}).
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				Current(dashboard.VariableOption{Text: dashboard.StringOrArrayOfString{ArrayOfString: []string{"All"}}, Value: dashboard.StringOrArrayOfString{ArrayOfString: []string{"$__all"}}}).
				Multi(true).
				Refresh(2).
				Sort(1).
				IncludeAll(true).
				AllValue(".*").
				Definition("label_values(silo_quota:cpu_capacity{oxide_host=\"$oxide_host\"}, silo_name)")}).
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
			Id(1)).
		WithPanel(table.NewPanelBuilder().
			Id(2).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr(`
					(
					    max by (silo_id, silo_name) (
					      silo_quota:cpu_capacity{oxide_host="$oxide_host",silo_name!="",silo_name=~"$silo_name"}
					    )
					  or
					    label_replace(
					      max by (silo_id) (
					        silo_quota:cpu_capacity{oxide_host="$oxide_host",silo_name="",silo_name=~"$silo_name"}
					      ),
					      "silo_name",
					      "$1",
					      "silo_id",
					      "(.*)"
					    )
					)
				`).
				Format("table").
				Instant().
				RefId("A"),
				prometheus.NewDataqueryBuilder().
					Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
					EditorMode("code").
					Expr(`
						(
						    max by (silo_id, silo_name) (
						      silo_quota:cpu_provisioned{oxide_host="$oxide_host",silo_name!="",silo_name=~"$silo_name"}
						    )
						  or
						    label_replace(
						      max by (silo_id) (
						        silo_quota:cpu_provisioned{oxide_host="$oxide_host",silo_name="",silo_name=~"$silo_name"}
						      ),
						      "silo_name",
						      "$1",
						      "silo_id",
						      "(.*)"
						    )
						)
					`).
					Format("table").
					Instant().
					RefId("B"),
				prometheus.NewDataqueryBuilder().
					Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
					EditorMode("code").
					Expr(`
						  (
						      max by (silo_id, silo_name) (
						        silo_quota:cpu_provisioned{oxide_host="$oxide_host",silo_name!="",silo_name=~"$silo_name"}
						      )
						    or
						      label_replace(
						        max by (silo_id) (
						          silo_quota:cpu_provisioned{oxide_host="$oxide_host",silo_name="",silo_name=~"$silo_name"}
						        ),
						        "silo_name",
						        "$1",
						        "silo_id",
						        "(.*)"
						      )
						  )
						/
						  (
						      (
						          max by (silo_id, silo_name) (
						            silo_quota:cpu_capacity{oxide_host="$oxide_host",silo_name!="",silo_name=~"$silo_name"}
						          )
						        or
						          label_replace(
						            max by (silo_id) (
						              silo_quota:cpu_capacity{oxide_host="$oxide_host",silo_name="",silo_name=~"$silo_name"}
						            ),
						            "silo_name",
						            "$1",
						            "silo_id",
						            "(.*)"
						          )
						      )
						    >
						      0
						  )
					`).
					Format("table").
					Instant().
					RefId("C")}).
			Title("Silo quota utilization").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			Height(10).
			Span(14).
			RepeatDirection("h").
			Transformations([]dashboard.DataTransformerConfig{dashboard.DataTransformerConfig{Id: "merge", Options: map[string]interface{}{}},
				dashboard.DataTransformerConfig{Id: "organize", Options: map[string]interface{}{"excludeByName": map[string]interface{}{"Time": true, "silo_id": true}, "indexByName": map[string]interface{}{"Value #A": 1, "Value #B": 2, "Value #C": 3, "silo_name": 0}, "renameByName": map[string]interface{}{"Value #A": "Capacity", "Value #B": "Provisioned", "Value #C": "Utilization", "silo_name": "Silo"}}}}).
			WithOverride(dashboard.MatcherConfig{Id: "byRegexp", Options: "Capacity|Provisioned"}, []dashboard.DynamicConfigValue{dashboard.DynamicConfigValue{Id: "unit", Value: "suffix: vCPU"},
				dashboard.DynamicConfigValue{Id: "min", Value: 0},
				dashboard.DynamicConfigValue{Id: "color", Value: map[string]interface{}{"fixedColor": "blue", "mode": "fixed"}},
				dashboard.DynamicConfigValue{Id: "custom.cellOptions", Value: map[string]interface{}{"mode": "basic", "type": "gauge", "valueDisplayMode": "text"}}}).
			WithOverride(dashboard.MatcherConfig{Id: "byName", Options: "Utilization"}, []dashboard.DynamicConfigValue{dashboard.DynamicConfigValue{Id: "unit", Value: "percentunit"},
				dashboard.DynamicConfigValue{Id: "min", Value: 0},
				dashboard.DynamicConfigValue{Id: "max", Value: 1},
				dashboard.DynamicConfigValue{Id: "color", Value: map[string]interface{}{"mode": "continuous-GrYlRd"}},
				dashboard.DynamicConfigValue{Id: "custom.cellOptions", Value: map[string]interface{}{"mode": "basic", "type": "gauge", "valueDisplayMode": "text"}}}).
			SortBy([]cog.Builder[common.TableSortByFieldState]{common.NewTableSortByFieldStateBuilder().
				DisplayName("Utilization").
				Desc(true)}).
			Footer(common.NewTableFooterOptionsBuilder().
				Show(true).
				Reducer([]string{"sum"}).
				Fields([]string{"Capacity",
					"Provisioned"}).
				CountRows(false)).
			Align("auto").
			CellOptions(common.TableAutoCellOptionsOrTableSparklineCellOptionsOrTableBarGaugeCellOptionsOrTableColoredBackgroundCellOptionsOrTableColorTextCellOptionsOrTableImageCellOptionsOrTableDataLinksCellOptionsOrTableActionsCellOptionsOrTableJsonViewCellOptions{TableAutoCellOptions: cog.ToPtr[common.TableAutoCellOptions](common.TableAutoCellOptions{Type: "auto"})})).
		WithPanel(bargauge.NewPanelBuilder().
			Id(3).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr(`
					sort_desc(
					  topk(
					    10,
					      (
					          max by (silo_name, project_id, project_name) (
					            project_quota:cpu_provisioned{oxide_host="$oxide_host",project_name!="",silo_name=~"$silo_name"}
					          )
					        or
					          label_replace(
					            max by (silo_name, project_id) (
					              project_quota:cpu_provisioned{oxide_host="$oxide_host",project_name="",silo_name=~"$silo_name"}
					            ),
					            "project_name",
					            "$1",
					            "project_id",
					            "(.*)"
					          )
					      )
					    >
					      0
					  )
					)
				`).
				Instant().
				LegendFormat("{{silo_name}} / {{project_name}}").
				RefId("A")}).
			Title("Top projects by provisioned").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			Height(10).
			Span(10).
			RepeatDirection("h").
			Unit("suffix: vCPU").
			Min(0).
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{dashboard.Threshold{Value: cog.ToPtr[float64](0), Color: "green"}})).
			ColorScheme(dashboard.NewFieldColorBuilder().
				Mode("fixed").
				FixedColor("blue")).
			DisplayMode("basic").
			ValueMode("color").
			NamePlacement("left").
			ShowUnfilled(false).
			Sizing("").
			MinVizWidth(0).
			MinVizHeight(0).
			Legend(common.NewVizLegendOptionsBuilder().
				DisplayMode("").
				Placement("").
				ShowLegend(false)).
			ReduceOptions(common.NewReduceDataOptionsBuilder().
				Values(false).
				Calcs([]string{"lastNotNull"})).
			MaxVizHeight(0).
			Orientation("horizontal")).
		WithPanel(timeseries.NewPanelBuilder().
			Id(4).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr(`
					  (
					      max by (silo_id, silo_name) (
					        silo_quota:cpu_provisioned{oxide_host="$oxide_host",silo_name!="",silo_name=~"$silo_name"}
					      )
					    or
					      label_replace(
					        max by (silo_id) (
					          silo_quota:cpu_provisioned{oxide_host="$oxide_host",silo_name="",silo_name=~"$silo_name"}
					        ),
					        "silo_name",
					        "$1",
					        "silo_id",
					        "(.*)"
					      )
					  )
					/
					  (
					      (
					          max by (silo_id, silo_name) (
					            silo_quota:cpu_capacity{oxide_host="$oxide_host",silo_name!="",silo_name=~"$silo_name"}
					          )
					        or
					          label_replace(
					            max by (silo_id) (
					              silo_quota:cpu_capacity{oxide_host="$oxide_host",silo_name="",silo_name=~"$silo_name"}
					            ),
					            "silo_name",
					            "$1",
					            "silo_id",
					            "(.*)"
					          )
					      )
					    >
					      0
					  )
				`).
				LegendFormat("{{silo_name}}").
				RefId("A")}).
			Title("Silo quota utilization over time").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			Height(8).
			Span(24).
			RepeatDirection("h").
			Unit("percentunit").
			Min(0).
			Max(1).
			ColorScheme(dashboard.NewFieldColorBuilder().
				Mode("palette-classic-by-name")).
			WithOverride(dashboard.MatcherConfig{Id: "byValue", Options: map[string]interface{}{"op": "lte", "reducer": "max", "value": 0}}, []dashboard.DynamicConfigValue{dashboard.DynamicConfigValue{Id: "custom.hideFrom", Value: map[string]interface{}{"legend": true, "tooltip": true, "viz": true}}}).
			Legend(common.NewVizLegendOptionsBuilder().
				DisplayMode("table").
				Placement("right").
				ShowLegend(true).
				SortBy("Last *").
				SortDesc(true).
				Calcs([]string{"max",
					"lastNotNull"})).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("multi").
				Sort("desc")).
			ShowPoints("never")).
		WithRow(dashboard.NewRowBuilder("Memory").
			Title("Memory").
			Id(5)).
		WithPanel(table.NewPanelBuilder().
			Id(6).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr(`
					(
					    max by (silo_id, silo_name) (
					      silo_quota:memory_capacity{oxide_host="$oxide_host",silo_name!="",silo_name=~"$silo_name"}
					    )
					  or
					    label_replace(
					      max by (silo_id) (
					        silo_quota:memory_capacity{oxide_host="$oxide_host",silo_name="",silo_name=~"$silo_name"}
					      ),
					      "silo_name",
					      "$1",
					      "silo_id",
					      "(.*)"
					    )
					)
				`).
				Format("table").
				Instant().
				RefId("A"),
				prometheus.NewDataqueryBuilder().
					Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
					EditorMode("code").
					Expr(`
						(
						    max by (silo_id, silo_name) (
						      silo_quota:memory_provisioned{oxide_host="$oxide_host",silo_name!="",silo_name=~"$silo_name"}
						    )
						  or
						    label_replace(
						      max by (silo_id) (
						        silo_quota:memory_provisioned{oxide_host="$oxide_host",silo_name="",silo_name=~"$silo_name"}
						      ),
						      "silo_name",
						      "$1",
						      "silo_id",
						      "(.*)"
						    )
						)
					`).
					Format("table").
					Instant().
					RefId("B"),
				prometheus.NewDataqueryBuilder().
					Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
					EditorMode("code").
					Expr(`
						  (
						      max by (silo_id, silo_name) (
						        silo_quota:memory_provisioned{oxide_host="$oxide_host",silo_name!="",silo_name=~"$silo_name"}
						      )
						    or
						      label_replace(
						        max by (silo_id) (
						          silo_quota:memory_provisioned{oxide_host="$oxide_host",silo_name="",silo_name=~"$silo_name"}
						        ),
						        "silo_name",
						        "$1",
						        "silo_id",
						        "(.*)"
						      )
						  )
						/
						  (
						      (
						          max by (silo_id, silo_name) (
						            silo_quota:memory_capacity{oxide_host="$oxide_host",silo_name!="",silo_name=~"$silo_name"}
						          )
						        or
						          label_replace(
						            max by (silo_id) (
						              silo_quota:memory_capacity{oxide_host="$oxide_host",silo_name="",silo_name=~"$silo_name"}
						            ),
						            "silo_name",
						            "$1",
						            "silo_id",
						            "(.*)"
						          )
						      )
						    >
						      0
						  )
					`).
					Format("table").
					Instant().
					RefId("C")}).
			Title("Silo quota utilization").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			Height(10).
			Span(14).
			RepeatDirection("h").
			Transformations([]dashboard.DataTransformerConfig{dashboard.DataTransformerConfig{Id: "merge", Options: map[string]interface{}{}},
				dashboard.DataTransformerConfig{Id: "organize", Options: map[string]interface{}{"excludeByName": map[string]interface{}{"silo_id": true, "Time": true}, "indexByName": map[string]interface{}{"Value #A": 1, "Value #B": 2, "Value #C": 3, "silo_name": 0}, "renameByName": map[string]interface{}{"silo_name": "Silo", "Value #A": "Capacity", "Value #B": "Provisioned", "Value #C": "Utilization"}}}}).
			WithOverride(dashboard.MatcherConfig{Id: "byRegexp", Options: "Capacity|Provisioned"}, []dashboard.DynamicConfigValue{dashboard.DynamicConfigValue{Id: "unit", Value: "bytes"},
				dashboard.DynamicConfigValue{Id: "min", Value: 0},
				dashboard.DynamicConfigValue{Id: "color", Value: map[string]interface{}{"fixedColor": "blue", "mode": "fixed"}},
				dashboard.DynamicConfigValue{Id: "custom.cellOptions", Value: map[string]interface{}{"mode": "basic", "type": "gauge", "valueDisplayMode": "text"}}}).
			WithOverride(dashboard.MatcherConfig{Id: "byName", Options: "Utilization"}, []dashboard.DynamicConfigValue{dashboard.DynamicConfigValue{Id: "unit", Value: "percentunit"},
				dashboard.DynamicConfigValue{Id: "min", Value: 0},
				dashboard.DynamicConfigValue{Id: "max", Value: 1},
				dashboard.DynamicConfigValue{Id: "color", Value: map[string]interface{}{"mode": "continuous-GrYlRd"}},
				dashboard.DynamicConfigValue{Id: "custom.cellOptions", Value: map[string]interface{}{"mode": "basic", "type": "gauge", "valueDisplayMode": "text"}}}).
			SortBy([]cog.Builder[common.TableSortByFieldState]{common.NewTableSortByFieldStateBuilder().
				DisplayName("Utilization").
				Desc(true)}).
			Footer(common.NewTableFooterOptionsBuilder().
				Show(true).
				Reducer([]string{"sum"}).
				Fields([]string{"Capacity",
					"Provisioned"}).
				CountRows(false)).
			Align("auto").
			CellOptions(common.TableAutoCellOptionsOrTableSparklineCellOptionsOrTableBarGaugeCellOptionsOrTableColoredBackgroundCellOptionsOrTableColorTextCellOptionsOrTableImageCellOptionsOrTableDataLinksCellOptionsOrTableActionsCellOptionsOrTableJsonViewCellOptions{TableAutoCellOptions: cog.ToPtr[common.TableAutoCellOptions](common.TableAutoCellOptions{Type: "auto"})})).
		WithPanel(bargauge.NewPanelBuilder().
			Id(7).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr(`
					sort_desc(
					  topk(
					    10,
					      (
					          max by (silo_name, project_id, project_name) (
					            project_quota:memory_provisioned{oxide_host="$oxide_host",project_name!="",silo_name=~"$silo_name"}
					          )
					        or
					          label_replace(
					            max by (silo_name, project_id) (
					              project_quota:memory_provisioned{oxide_host="$oxide_host",project_name="",silo_name=~"$silo_name"}
					            ),
					            "project_name",
					            "$1",
					            "project_id",
					            "(.*)"
					          )
					      )
					    >
					      0
					  )
					)
				`).
				Instant().
				LegendFormat("{{silo_name}} / {{project_name}}").
				RefId("A")}).
			Title("Top projects by provisioned").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			Height(10).
			Span(10).
			RepeatDirection("h").
			Unit("bytes").
			Min(0).
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{dashboard.Threshold{Value: cog.ToPtr[float64](0), Color: "green"}})).
			ColorScheme(dashboard.NewFieldColorBuilder().
				Mode("fixed").
				FixedColor("blue")).
			DisplayMode("basic").
			ValueMode("color").
			NamePlacement("left").
			ShowUnfilled(false).
			Sizing("").
			MinVizWidth(0).
			MinVizHeight(0).
			Legend(common.NewVizLegendOptionsBuilder().
				DisplayMode("").
				Placement("").
				ShowLegend(false)).
			ReduceOptions(common.NewReduceDataOptionsBuilder().
				Values(false).
				Calcs([]string{"lastNotNull"})).
			MaxVizHeight(0).
			Orientation("horizontal")).
		WithPanel(timeseries.NewPanelBuilder().
			Id(8).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr(`
					  (
					      max by (silo_id, silo_name) (
					        silo_quota:memory_provisioned{oxide_host="$oxide_host",silo_name!="",silo_name=~"$silo_name"}
					      )
					    or
					      label_replace(
					        max by (silo_id) (
					          silo_quota:memory_provisioned{oxide_host="$oxide_host",silo_name="",silo_name=~"$silo_name"}
					        ),
					        "silo_name",
					        "$1",
					        "silo_id",
					        "(.*)"
					      )
					  )
					/
					  (
					      (
					          max by (silo_id, silo_name) (
					            silo_quota:memory_capacity{oxide_host="$oxide_host",silo_name!="",silo_name=~"$silo_name"}
					          )
					        or
					          label_replace(
					            max by (silo_id) (
					              silo_quota:memory_capacity{oxide_host="$oxide_host",silo_name="",silo_name=~"$silo_name"}
					            ),
					            "silo_name",
					            "$1",
					            "silo_id",
					            "(.*)"
					          )
					      )
					    >
					      0
					  )
				`).
				LegendFormat("{{silo_name}}").
				RefId("A")}).
			Title("Silo quota utilization over time").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			Height(8).
			Span(24).
			RepeatDirection("h").
			Unit("percentunit").
			Min(0).
			Max(1).
			ColorScheme(dashboard.NewFieldColorBuilder().
				Mode("palette-classic-by-name")).
			WithOverride(dashboard.MatcherConfig{Id: "byValue", Options: map[string]interface{}{"reducer": "max", "value": 0, "op": "lte"}}, []dashboard.DynamicConfigValue{dashboard.DynamicConfigValue{Id: "custom.hideFrom", Value: map[string]interface{}{"legend": true, "tooltip": true, "viz": true}}}).
			Legend(common.NewVizLegendOptionsBuilder().
				DisplayMode("table").
				Placement("right").
				ShowLegend(true).
				SortBy("Last *").
				SortDesc(true).
				Calcs([]string{"max",
					"lastNotNull"})).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("multi").
				Sort("desc")).
			ShowPoints("never")).
		WithRow(dashboard.NewRowBuilder("Virtual storage").
			Title("Virtual storage").
			Id(9)).
		WithPanel(table.NewPanelBuilder().
			Id(10).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr(`
					(
					    max by (silo_id, silo_name) (
					      silo_quota:virtual_storage_capacity{oxide_host="$oxide_host",silo_name!="",silo_name=~"$silo_name"}
					    )
					  or
					    label_replace(
					      max by (silo_id) (
					        silo_quota:virtual_storage_capacity{oxide_host="$oxide_host",silo_name="",silo_name=~"$silo_name"}
					      ),
					      "silo_name",
					      "$1",
					      "silo_id",
					      "(.*)"
					    )
					)
				`).
				Format("table").
				Instant().
				RefId("A"),
				prometheus.NewDataqueryBuilder().
					Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
					EditorMode("code").
					Expr(`
						(
						    max by (silo_id, silo_name) (
						      silo_quota:virtual_storage_provisioned{oxide_host="$oxide_host",silo_name!="",silo_name=~"$silo_name"}
						    )
						  or
						    label_replace(
						      max by (silo_id) (
						        silo_quota:virtual_storage_provisioned{oxide_host="$oxide_host",silo_name="",silo_name=~"$silo_name"}
						      ),
						      "silo_name",
						      "$1",
						      "silo_id",
						      "(.*)"
						    )
						)
					`).
					Format("table").
					Instant().
					RefId("B"),
				prometheus.NewDataqueryBuilder().
					Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
					EditorMode("code").
					Expr(`
						  (
						      max by (silo_id, silo_name) (
						        silo_quota:virtual_storage_provisioned{oxide_host="$oxide_host",silo_name!="",silo_name=~"$silo_name"}
						      )
						    or
						      label_replace(
						        max by (silo_id) (
						          silo_quota:virtual_storage_provisioned{oxide_host="$oxide_host",silo_name="",silo_name=~"$silo_name"}
						        ),
						        "silo_name",
						        "$1",
						        "silo_id",
						        "(.*)"
						      )
						  )
						/
						  (
						      (
						          max by (silo_id, silo_name) (
						            silo_quota:virtual_storage_capacity{oxide_host="$oxide_host",silo_name!="",silo_name=~"$silo_name"}
						          )
						        or
						          label_replace(
						            max by (silo_id) (
						              silo_quota:virtual_storage_capacity{oxide_host="$oxide_host",silo_name="",silo_name=~"$silo_name"}
						            ),
						            "silo_name",
						            "$1",
						            "silo_id",
						            "(.*)"
						          )
						      )
						    >
						      0
						  )
					`).
					Format("table").
					Instant().
					RefId("C")}).
			Title("Silo quota utilization").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			Height(10).
			Span(14).
			RepeatDirection("h").
			Transformations([]dashboard.DataTransformerConfig{dashboard.DataTransformerConfig{Id: "merge", Options: map[string]interface{}{}},
				dashboard.DataTransformerConfig{Id: "organize", Options: map[string]interface{}{"renameByName": map[string]interface{}{"Value #A": "Capacity", "Value #B": "Provisioned", "Value #C": "Utilization", "silo_name": "Silo"}, "excludeByName": map[string]interface{}{"silo_id": true, "Time": true}, "indexByName": map[string]interface{}{"Value #A": 1, "Value #B": 2, "Value #C": 3, "silo_name": 0}}}}).
			WithOverride(dashboard.MatcherConfig{Id: "byRegexp", Options: "Capacity|Provisioned"}, []dashboard.DynamicConfigValue{dashboard.DynamicConfigValue{Id: "unit", Value: "bytes"},
				dashboard.DynamicConfigValue{Id: "min", Value: 0},
				dashboard.DynamicConfigValue{Id: "color", Value: map[string]interface{}{"fixedColor": "blue", "mode": "fixed"}},
				dashboard.DynamicConfigValue{Id: "custom.cellOptions", Value: map[string]interface{}{"mode": "basic", "type": "gauge", "valueDisplayMode": "text"}}}).
			WithOverride(dashboard.MatcherConfig{Id: "byName", Options: "Utilization"}, []dashboard.DynamicConfigValue{dashboard.DynamicConfigValue{Id: "unit", Value: "percentunit"},
				dashboard.DynamicConfigValue{Id: "min", Value: 0},
				dashboard.DynamicConfigValue{Id: "max", Value: 1},
				dashboard.DynamicConfigValue{Id: "color", Value: map[string]interface{}{"mode": "continuous-GrYlRd"}},
				dashboard.DynamicConfigValue{Id: "custom.cellOptions", Value: map[string]interface{}{"mode": "basic", "type": "gauge", "valueDisplayMode": "text"}}}).
			SortBy([]cog.Builder[common.TableSortByFieldState]{common.NewTableSortByFieldStateBuilder().
				DisplayName("Utilization").
				Desc(true)}).
			Footer(common.NewTableFooterOptionsBuilder().
				Show(true).
				Reducer([]string{"sum"}).
				Fields([]string{"Capacity",
					"Provisioned"}).
				CountRows(false)).
			Align("auto").
			CellOptions(common.TableAutoCellOptionsOrTableSparklineCellOptionsOrTableBarGaugeCellOptionsOrTableColoredBackgroundCellOptionsOrTableColorTextCellOptionsOrTableImageCellOptionsOrTableDataLinksCellOptionsOrTableActionsCellOptionsOrTableJsonViewCellOptions{TableAutoCellOptions: cog.ToPtr[common.TableAutoCellOptions](common.TableAutoCellOptions{Type: "auto"})})).
		WithPanel(bargauge.NewPanelBuilder().
			Id(11).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr(`
					sort_desc(
					  topk(
					    10,
					      (
					          max by (silo_name, project_id, project_name) (
					            project_quota:virtual_storage_provisioned{oxide_host="$oxide_host",project_name!="",silo_name=~"$silo_name"}
					          )
					        or
					          label_replace(
					            max by (silo_name, project_id) (
					              project_quota:virtual_storage_provisioned{oxide_host="$oxide_host",project_name="",silo_name=~"$silo_name"}
					            ),
					            "project_name",
					            "$1",
					            "project_id",
					            "(.*)"
					          )
					      )
					    >
					      0
					  )
					)
				`).
				Instant().
				LegendFormat("{{silo_name}} / {{project_name}}").
				RefId("A")}).
			Title("Top projects by provisioned").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			Height(10).
			Span(10).
			RepeatDirection("h").
			Unit("bytes").
			Min(0).
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{dashboard.Threshold{Value: cog.ToPtr[float64](0), Color: "green"}})).
			ColorScheme(dashboard.NewFieldColorBuilder().
				Mode("fixed").
				FixedColor("blue")).
			DisplayMode("basic").
			ValueMode("color").
			NamePlacement("left").
			ShowUnfilled(false).
			Sizing("").
			MinVizWidth(0).
			MinVizHeight(0).
			Legend(common.NewVizLegendOptionsBuilder().
				DisplayMode("").
				Placement("").
				ShowLegend(false)).
			ReduceOptions(common.NewReduceDataOptionsBuilder().
				Values(false).
				Calcs([]string{"lastNotNull"})).
			MaxVizHeight(0).
			Orientation("horizontal")).
		WithPanel(timeseries.NewPanelBuilder().
			Id(12).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
				EditorMode("code").
				Expr(`
					  (
					      max by (silo_id, silo_name) (
					        silo_quota:virtual_storage_provisioned{oxide_host="$oxide_host",silo_name!="",silo_name=~"$silo_name"}
					      )
					    or
					      label_replace(
					        max by (silo_id) (
					          silo_quota:virtual_storage_provisioned{oxide_host="$oxide_host",silo_name="",silo_name=~"$silo_name"}
					        ),
					        "silo_name",
					        "$1",
					        "silo_id",
					        "(.*)"
					      )
					  )
					/
					  (
					      (
					          max by (silo_id, silo_name) (
					            silo_quota:virtual_storage_capacity{oxide_host="$oxide_host",silo_name!="",silo_name=~"$silo_name"}
					          )
					        or
					          label_replace(
					            max by (silo_id) (
					              silo_quota:virtual_storage_capacity{oxide_host="$oxide_host",silo_name="",silo_name=~"$silo_name"}
					            ),
					            "silo_name",
					            "$1",
					            "silo_id",
					            "(.*)"
					          )
					      )
					    >
					      0
					  )
				`).
				LegendFormat("{{silo_name}}").
				RefId("A")}).
			Title("Silo quota utilization over time").
			Datasource(common.DataSourceRef{Type: cog.ToPtr[string]("prometheus"), Uid: cog.ToPtr[string]("${datasource}")}).
			Height(8).
			Span(24).
			RepeatDirection("h").
			Unit("percentunit").
			Min(0).
			Max(1).
			ColorScheme(dashboard.NewFieldColorBuilder().
				Mode("palette-classic-by-name")).
			WithOverride(dashboard.MatcherConfig{Id: "byValue", Options: map[string]interface{}{"op": "lte", "reducer": "max", "value": 0}}, []dashboard.DynamicConfigValue{dashboard.DynamicConfigValue{Id: "custom.hideFrom", Value: map[string]interface{}{"legend": true, "tooltip": true, "viz": true}}}).
			Legend(common.NewVizLegendOptionsBuilder().
				DisplayMode("table").
				Placement("right").
				ShowLegend(true).
				SortBy("Last *").
				SortDesc(true).
				Calcs([]string{"max",
					"lastNotNull"})).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("multi").
				Sort("desc")).
			ShowPoints("never"))
}
