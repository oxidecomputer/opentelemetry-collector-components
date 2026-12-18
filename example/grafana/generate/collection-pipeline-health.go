package main

import (
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/cog/variants"
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/heatmap"
	"github.com/grafana/grafana-foundation-sdk/go/prometheus"
	"github.com/grafana/grafana-foundation-sdk/go/table"
	"github.com/grafana/grafana-foundation-sdk/go/timeseries"
)

func CollectionPipelineHealth() *dashboard.DashboardBuilder {
	return dashboard.NewDashboardBuilder("Collection pipeline health").Time("now-1h", "now").
		Uid("collection-pipeline-health").
		Title("Collection pipeline health").
		Editable().
		Variables([]cog.Builder[dashboard.VariableModel]{
			datasourceVariable("prometheus", "Prometheus"),
			dashboard.NewQueryVariableBuilder("receiver").
				Name("receiver").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"qryType": 1, "query": "label_values(receiver)"}}).
				Datasource(promDatasource).
				Current(dashboard.VariableOption{Selected: cog.ToPtr[bool](true), Text: dashboard.StringOrArrayOfString{ArrayOfString: []string{"All"}}, Value: dashboard.StringOrArrayOfString{ArrayOfString: []string{"$__all"}}}).
				Multi(true).
				Refresh(1).
				IncludeAll(true).
				Definition("label_values(receiver)"),
			dashboard.NewQueryVariableBuilder("oxide_host").
				Name("oxide_host").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"qryType": 1, "query": "label_values(oxide_host)"}}).
				Datasource(promDatasource).
				Current(dashboard.VariableOption{Selected: cog.ToPtr[bool](true), Text: dashboard.StringOrArrayOfString{ArrayOfString: []string{"All"}}, Value: dashboard.StringOrArrayOfString{ArrayOfString: []string{"$__all"}}}).
				Multi(true).
				Refresh(1).
				IncludeAll(true).
				Definition("label_values(oxide_host)"),
		}).
		WithRow(dashboard.NewRowBuilder("Prometheus scrape health").
			Title("Prometheus scrape health").
			Id(23)).
		WithPanel(timeseries.NewPanelBuilder().
			Id(24).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(promDatasource).
				EditorMode("code").
				Expr(`up`).
				LegendFormat("{{job}} {{instance}}")}).
			Title("Scrape up by target").
			Datasource(promDatasource).
			Height(8).
			Span(24).
			Unit("none").
			Min(0).
			Max(1).
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{{Color: "green"}})).
			Legend(common.NewVizLegendOptionsBuilder().
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("multi").
				Sort("desc")).
			LineWidth(2).
			LineInterpolation("stepAfter").
			FillOpacity(10).
			ShowPoints("never")).
		WithRow(dashboard.NewRowBuilder("Metrics receiver").
			Title("Metrics receiver").
			Id(10)).
		WithPanel(timeseries.NewPanelBuilder().
			Id(4).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(promDatasource).
				EditorMode("code").
				Expr(`
					sum by (receiver) (
					  rate(otelcol_receiver_accepted_metric_points_total{receiver=~"$receiver"}[$__rate_interval])
					)
				`)}).
			Title("Accepted metric points").
			Datasource(promDatasource).
			Height(8).
			Unit("count:points/s").
			Legend(common.NewVizLegendOptionsBuilder().
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("single").
				Sort("none"))).
		WithPanel(timeseries.NewPanelBuilder().
			Id(1).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(promDatasource).
				EditorMode("code").
				Expr(`
					sum by (receiver) (
					  rate(otelcol_scraper_errored_metric_points_total{receiver=~"$receiver"}[$__rate_interval])
					)
				`)}).
			Title("Query and parse failures").
			Datasource(promDatasource).
			Height(8).
			Unit("count:points/s").
			Legend(common.NewVizLegendOptionsBuilder().
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("single").
				Sort("none"))).
		WithPanel(timeseries.NewPanelBuilder().
			Id(2).
			Targets([]cog.Builder[variants.Dataquery]{
				prometheus.NewDataqueryBuilder().
					EditorMode("code").
					Expr(`sum by (oxide_host) (oxide_receiver_scrape_duration_seconds{oxide_host=~"$oxide_host"})`),
			}).
			Title("Scrape duration").
			Datasource(promDatasource).
			Height(8).
			Unit("s").
			Legend(common.NewVizLegendOptionsBuilder().
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("single").
				Sort("none"))).
		WithPanel(timeseries.NewPanelBuilder().
			Id(30).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				EditorMode("code").
				Expr(`
					sum by (oxide_host) (
					  increase(oxide_receiver_scrape_window_truncate_duration_seconds_total[$__rate_interval])
					)
				`).
				LegendFormat("{{oxide_host}}")}).
			Title("Window truncation").
			Datasource(promDatasource).
			Height(8).
			Unit("s").
			Legend(common.NewVizLegendOptionsBuilder().
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("single").
				Sort("none"))).
		WithRow(dashboard.NewRowBuilder("Audit log receiver").
			Title("Audit log receiver").
			Id(11)).
		WithPanel(timeseries.NewPanelBuilder().
			Id(5).
			Targets([]cog.Builder[variants.Dataquery]{
				prometheus.NewDataqueryBuilder().
					Datasource(promDatasource).
					EditorMode("code").
					Expr(`sum by (receiver) (rate(otelcol_scraper_scraped_log_records_total{receiver=~"$receiver"}[$__rate_interval]))`),
			}).
			Title("Scraped log records").
			Datasource(promDatasource).
			Height(8).
			Span(8).
			Unit("count:records/s").
			Legend(common.NewVizLegendOptionsBuilder().
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("single").
				Sort("none"))).
		WithPanel(timeseries.NewPanelBuilder().
			Id(6).
			Targets([]cog.Builder[variants.Dataquery]{
				prometheus.NewDataqueryBuilder().
					Datasource(promDatasource).
					EditorMode("code").
					Expr(`sum by (receiver) (rate(otelcol_scraper_errored_log_records_total{receiver=~"$receiver"}[$__rate_interval]))`),
			}).
			Title("Errored log records").
			Datasource(promDatasource).
			Height(8).
			Span(8).
			Unit("count:records/s").
			Legend(common.NewVizLegendOptionsBuilder().
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("single").
				Sort("none"))).
		WithPanel(timeseries.NewPanelBuilder().
			Id(7).
			Targets([]cog.Builder[variants.Dataquery]{
				prometheus.NewDataqueryBuilder().
					EditorMode("code").
					Expr(`sum by (oxide_host) (oxide_audit_logs_receiver_scrape_duration_seconds{oxide_host=~"$oxide_host"})`),
			}).
			Title("Scrape duration").
			Datasource(promDatasource).
			Height(8).
			Span(8).
			Unit("s").
			Legend(common.NewVizLegendOptionsBuilder().
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("single").
				Sort("none"))).
		WithRow(dashboard.NewRowBuilder("Oximeter health").
			Title("Oximeter health").
			Id(13)).
		WithPanel(timeseries.NewPanelBuilder().
			Id(14).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(promDatasource).
				EditorMode("code").
				Expr(`
					sum by (oxide_host, target_name) (
					  rate(kstat_sampler:samples_dropped_total{oxide_host=~"$oxide_host"}[$__rate_interval])
					)
				`).
				LegendFormat("{{oxide_host}} {{target_name}}")}).
			Title("Dropped samples by target").
			Datasource(promDatasource).
			Height(8).
			Unit("count:samples/s").
			Legend(common.NewVizLegendOptionsBuilder().
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("multi").
				Sort("none")).
			FillOpacity(10)).
		WithPanel(timeseries.NewPanelBuilder().
			Id(15).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(promDatasource).
				EditorMode("code").
				Expr(`
					sum by (oxide_host, reason) (
					  rate(oximeter_collector:failed_collections_total{oxide_host=~"$oxide_host"}[$__rate_interval])
					)
				`).
				LegendFormat("{{oxide_host}} {{reason}}")}).
			Title("Failed collections by reason").
			Datasource(promDatasource).
			Height(8).
			Unit("count:collections/s").
			Legend(common.NewVizLegendOptionsBuilder().
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("multi").
				Sort("none")).
			FillOpacity(10)).
		WithPanel(timeseries.NewPanelBuilder().
			Id(17).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(promDatasource).
				EditorMode("code").
				Expr(`
					histogram_quantile(
					  0.95,
					  sum by (le) (
					    rate(
					      oximeter_collector:database_queue_depth_bucket{collector_sink="clickhouse-single",oxide_host=~"$oxide_host"}[$__rate_interval]
					    )
					  )
					)
				`).
				LegendFormat("p95")}).
			Title("Database queue depth p95").
			Datasource(promDatasource).
			Height(8).
			Legend(common.NewVizLegendOptionsBuilder().
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("multi").
				Sort("none")).
			FillOpacity(10)).
		WithPanel(heatmap.NewPanelBuilder().
			Id(18).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(promDatasource).
				EditorMode("code").
				Expr(`
					sum by (le) (
					  rate(
					    oximeter_collector:database_queue_depth_bucket{collector_sink="clickhouse-single",oxide_host=~"$oxide_host"}[$__rate_interval]
					  )
					)
				`).
				Format("heatmap").
				LegendFormat("{{le}}")}).
			Title("Database queue depth distribution").
			Datasource(promDatasource).
			Height(8).
			Color(heatmap.NewHeatmapColorOptionsBuilder().
				Mode("scheme").
				Scheme("Spectral").
				Fill("dark-orange").
				Scale("exponential").
				Exponent(0.5).
				Steps(64).
				Reverse(false)).
			RowsFrame(heatmap.NewRowsHeatmapOptionsBuilder().
				Layout("auto")).
			ShowValue("").
			YAxis(heatmap.NewYAxisConfigBuilder().
				Unit("short").
				Reverse(false).
				AxisPlacement("left")).
			ShowLegend().
			Tooltip(heatmap.NewHeatmapTooltipBuilder().
				Mode("single")).
			ScaleDistribution(common.NewScaleDistributionConfigBuilder().
				Type("log").
				Log(2)).
			HideFrom(common.NewHideSeriesConfigBuilder().
				Tooltip(false).
				Legend(false).
				Viz(false))).
		WithPanel(timeseries.NewPanelBuilder().
			Id(19).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(promDatasource).
				EditorMode("code").
				Expr(`
					sum by (collector_sink) (
					  rate(
					    oximeter_collector:database_samples_dropped_total{collector_sink="clickhouse-single",oxide_host=~"$oxide_host"}[$__rate_interval]
					  )
					)
				`).
				LegendFormat("{{collector_sink}}")}).
			Title("Database samples dropped").
			Datasource(promDatasource).
			Height(8).
			Unit("count:samples/s").
			Legend(common.NewVizLegendOptionsBuilder().
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("multi").
				Sort("none")).
			FillOpacity(10)).
		WithPanel(table.NewPanelBuilder().
			Id(20).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(promDatasource).
				EditorMode("code").
				Exemplar(false).
				Expr(`
					topk(
					  20,
					  sum by (producer_id, producer_port) (
					    rate(oximeter_collector:samples_collected_total{oxide_host=~"$oxide_host"}[$__rate_interval])
					  )
					)
				`).
				Format("table").
				Instant()}).
			Title("Top producers by samples collected").
			Datasource(promDatasource).
			Height(8).
			Transformations([]dashboard.DataTransformerConfig{{Id: "organize", Options: map[string]interface{}{"excludeByName": map[string]interface{}{"Time": true}, "includeByName": map[string]interface{}{}, "indexByName": map[string]interface{}{"Value": 2, "producer_id": 0, "producer_port": 1}, "renameByName": map[string]interface{}{"Value": "samples/s"}}}}).
			ColorScheme(dashboard.NewFieldColorBuilder().
				Mode("thresholds")).
			SortBy([]cog.Builder[common.TableSortByFieldState]{common.NewTableSortByFieldStateBuilder().
				DisplayName("samples/s").
				Desc(true)}).
			Footer(common.NewTableFooterOptionsBuilder().
				Show(false).
				CountRows(false)).
			Align("auto").
			CellOptions(common.TableAutoCellOptionsOrTableSparklineCellOptionsOrTableBarGaugeCellOptionsOrTableColoredBackgroundCellOptionsOrTableColorTextCellOptionsOrTableImageCellOptionsOrTableDataLinksCellOptionsOrTableActionsCellOptionsOrTableJsonViewCellOptions{TableAutoCellOptions: cog.ToPtr[common.TableAutoCellOptions](common.TableAutoCellOptions{Type: "auto"})}).
			Filterable(false)).
		WithPanel(timeseries.NewPanelBuilder().
			Id(22).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(promDatasource).
				EditorMode("code").
				Expr(`
					sum by (oxide_host, hostname) (
					  rate(kstat_sampler:expired_targets_total{oxide_host=~"$oxide_host"}[$__rate_interval])
					)
				`).
				LegendFormat("{{oxide_host}} {{hostname}}")}).
			Title("Expired sampler targets").
			Datasource(promDatasource).
			Height(8).
			Unit("count:targets/s").
			Min(0).
			Legend(common.NewVizLegendOptionsBuilder().
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("multi").
				Sort("none")).
			DrawStyle("bars").
			FillOpacity(50).
			SpanNulls(common.BoolOrFloat64{Bool: cog.ToPtr[bool](true)})).
		WithRow(dashboard.NewRowBuilder("Cardinality").
			Title("Cardinality").
			Id(12)).
		WithPanel(table.NewPanelBuilder().
			Id(3).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				EditorMode("code").
				Exemplar(false).
				Expr(`topk(20, count by (__name__, oxide_host) ({__name__=~".+",oxide_host=~"$oxide_host"}))`).
				Format("table").
				Instant().
				LegendFormat("{{__name__}} {{oxide_host}}")}).
			Title("Top metrics cardinality").
			Datasource(promDatasource).
			Height(8).
			Span(24).
			Transformations([]dashboard.DataTransformerConfig{{Id: "organize", Options: map[string]interface{}{"renameByName": map[string]interface{}{}, "excludeByName": map[string]interface{}{"Time": true}, "includeByName": map[string]interface{}{}, "indexByName": map[string]interface{}{}}}}).
			ColorScheme(dashboard.NewFieldColorBuilder().
				Mode("thresholds")).
			Footer(common.NewTableFooterOptionsBuilder().
				Show(false).
				CountRows(false)).
			Align("auto").
			CellOptions(common.TableAutoCellOptionsOrTableSparklineCellOptionsOrTableBarGaugeCellOptionsOrTableColoredBackgroundCellOptionsOrTableColorTextCellOptionsOrTableImageCellOptionsOrTableDataLinksCellOptionsOrTableActionsCellOptionsOrTableJsonViewCellOptions{TableAutoCellOptions: cog.ToPtr[common.TableAutoCellOptions](common.TableAutoCellOptions{Type: "auto"})}).
			Filterable(false)).
		WithRow(dashboard.NewRowBuilder("Collector resource use").
			Title("Collector resource use").
			Id(25)).
		WithPanel(timeseries.NewPanelBuilder().
			Id(26).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(promDatasource).
				EditorMode("code").
				Expr(`sum by (instance) (rate(otelcol_process_cpu_seconds_total[$__rate_interval]))`).
				LegendFormat("{{instance}}")}).
			Title("CPU use").
			Datasource(promDatasource).
			Height(8).
			Unit("suffix: cores").
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{{Value: cog.ToPtr[float64](0), Color: "green"}})).
			Legend(common.NewVizLegendOptionsBuilder().
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("multi").
				Sort("none"))).
		WithPanel(timeseries.NewPanelBuilder().
			Id(27).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(promDatasource).
				EditorMode("code").
				Expr(`max by (instance) (otelcol_process_memory_rss_bytes)`).
				LegendFormat("{{instance}}")}).
			Title("RSS").
			Datasource(promDatasource).
			Height(8).
			Unit("bytes").
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{{Value: cog.ToPtr[float64](0), Color: "green"}})).
			Legend(common.NewVizLegendOptionsBuilder().
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("multi").
				Sort("none"))).
		WithPanel(timeseries.NewPanelBuilder().
			Id(28).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(promDatasource).
				EditorMode("code").
				Expr(`max by (instance) (otelcol_process_runtime_heap_alloc_bytes)`).
				LegendFormat("{{instance}}")}).
			Title("Heap use").
			Datasource(promDatasource).
			Height(8).
			Unit("bytes").
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{{Value: cog.ToPtr[float64](0), Color: "green"}})).
			Legend(common.NewVizLegendOptionsBuilder().
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("multi").
				Sort("none"))).
		WithPanel(timeseries.NewPanelBuilder().
			Id(29).
			Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
				Datasource(promDatasource).
				EditorMode("code").
				Expr(`sum by (instance) (rate(otelcol_process_runtime_total_alloc_bytes_total[$__rate_interval]))`).
				LegendFormat("{{instance}}")}).
			Title("Allocation rate").
			Datasource(promDatasource).
			Height(8).
			Unit("Bps").
			Thresholds(dashboard.NewThresholdsConfigBuilder().
				Mode("absolute").
				Steps([]dashboard.Threshold{{Value: cog.ToPtr[float64](0), Color: "green"}})).
			Legend(common.NewVizLegendOptionsBuilder().
				ShowLegend(true)).
			Tooltip(common.NewVizTooltipOptionsBuilder().
				Mode("multi").
				Sort("none")))
}
