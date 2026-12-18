package main

import (
	"fmt"

	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/cog/variants"
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/prometheus"
	"github.com/grafana/grafana-foundation-sdk/go/table"
	"github.com/grafana/grafana-foundation-sdk/go/timeseries"
)

func SledResourceUtilization() *dashboard.DashboardBuilder {
	return dashboard.NewDashboardBuilder("Sled resource utilization").Time("now-1h", "now").
		Uid("sled-resource-utilization").
		Title("Sled resource utilization").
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
			dashboard.NewQueryVariableBuilder("sled_serial").
				Name("sled_serial").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"query": "label_values(sled_cpu:cpu_nsec_total{oxide_host=\"$oxide_host\"}, sled_serial)", "qryType": 1}}).
				Datasource(promDatasource).
				Current(dashboard.VariableOption{Selected: cog.ToPtr[bool](true), Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("All")}, Value: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("$__all")}}).
				Multi(true).
				Refresh(2).
				Sort(1).
				IncludeAll(true).
				AllValue(".*").
				Definition("label_values(sled_cpu:cpu_nsec_total{oxide_host=\"$oxide_host\"}, sled_serial)"),
		}).
		WithRow(dashboard.NewRowBuilder("CPU").
			Title("CPU").
			Id(5)).
		WithPanel(resourceTimeseries(1, "CPU utilization by sled", "percentunit", cpuLegend,
			promTarget(`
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
			`, "A").LegendFormat("{{sled_serial}}"))).
		WithPanel(resourceTimeseries(
			13,
			"Control plane vs instance CPU",
			"suffix: cores",
			cpuLegend,
			promTarget(
				zoneCores("", `,zone_type!="propolis-server"`),
				"A",
			).LegendFormat("control plane"),
			promTarget(
				zoneCores("", `,zone_type="propolis-server"`),
				"B",
			).LegendFormat("user instances"),
		).
			FillOpacity(35).
			Stacking(common.NewStackingConfigBuilder().
				Mode("normal"))).
		WithPanel(resourceTimeseries(
			12,
			"Control plane CPU by zone type",
			"suffix: cores",
			cpuLegend,
			promTarget(
				zoneCores(
					"zone_type",
					`,zone_name=~"oxz_.*",zone_type!="",zone_type!="propolis-server"`,
				),
				"A",
			).LegendFormat("{{zone_type}}"),
			promTarget(zoneCores("", `,zone_name="oxz_switch"`), "B").LegendFormat("switch"),
			promTarget(zoneCores("", `,zone_name="global"`), "C").LegendFormat("global"),
		)).
		WithPanel(resourceTimeseries(4, "Top zones by CPU", "suffix: cores", cpuLegend,
			promTarget(zoneLabels(fmt.Sprintf(`
				  %s
				and on (zone_name, sled_serial)
				  topk(
				    15,
				    sum by (zone_name, sled_serial) (
				      rate(zone:cpu_nsec_total{%s,state=~"sys|user"}[$__range] @ end())
				    )
				  )
			`, zoneCores("zone_name, sled_serial", ""), hostSledMatchers)), "A").LegendFormat("{{zone_type}} {{sled_serial}} {{zone_id}}")).
			// The legend goes below the graph so full zone names fit.
			Height(16).
			Legend(common.NewVizLegendOptionsBuilder().
				DisplayMode("table").
				Placement("bottom").
				ShowLegend(true).
				SortBy("Mean").
				SortDesc(true).
				Calcs(cpuLegend))).
		WithRow(dashboard.NewRowBuilder("Storage").
			Title("Storage").
			Id(7)).
		WithPanel(storageTable(8, "Top pools by allocated %", fmt.Sprintf(`
			sort_desc(topk(15, %s))
		`, poolAllocated), "percentunit", []field{{"sled_serial", "Sled"}, {"pool_name", "Pool"}, {"Value", "Allocated"}})).
		WithPanel(storageTable(9, "Top zones by storage", fmt.Sprintf(`
			sort_desc(topk(15, %s))
		`, zoneStorage()), "bytes", []field{{"zone_type", "Zone type"}, {"sled_serial", "Sled"}, {"Value", "Used"}}).
			Description("Zone root datasets plus durable datasets (CockroachDB, ClickHouse, DNS). " +
				"Excludes Crucible datasets and instance local storage."),
		)
}

const (
	hostSledMatchers = `oxide_host="$oxide_host",sled_serial=~"$sled_serial"`
	poolMatchers     = hostSledMatchers + `,pool_name!="rpool"`

	poolAllocated = `
	    last_over_time(zfs_pool:bytes_allocated{` + poolMatchers + `}[10m])
	  /
	    last_over_time(zfs_pool:bytes_total{` + poolMatchers + `}[10m])`

	// Datasets that belong to a single zone and whose bytes_used does not include
	// reservations.
	zoneDatasetKinds = "cockroachdb|clickhouse.*|internal_dns|external_dns"
)

var cpuLegend = []string{"mean", "max"}

// zoneCores returns zone CPU usage in cores, summed by the given labels.
func zoneCores(by, matchers string) string {
	return fmt.Sprintf(`
	  sum by (%s) (
	    rate(zone:cpu_nsec_total{%s,state=~"sys|user"%s}[$__rate_interval])
	  )
	/
	  1000000000`, by, hostSledMatchers, matchers)
}

// zoneLabels adds zone_type and zone_id labels to expr's series, parsed from
// zone_name oxz_<type>_<uuid>. Zones without a UUID, such as global, get their
// name as zone_type.
func zoneLabels(expr string) string {
	const pattern = `oxz_(.+)_([0-9a-f]{8}-[0-9a-f-]+)`
	return fmt.Sprintf(`
	label_replace(
	  label_replace(
	    label_replace(%s, "zone_type", "$1", "zone_name", "(.*)"),
	    "zone_type", "$1", "zone_name", "%s"
	  ),
	  "zone_id", "$2", "zone_name", "%s"
	)`, expr, pattern, pattern)
}

// zoneStorage sums each zone type's root datasets and durable datasets on each
// sled. A durable dataset is on the same sled as its zone's root.
func zoneStorage() string {
	return fmt.Sprintf(`
	sum by (zone_type, sled_serial) (
	    label_replace(
	      last_over_time(zfs_dataset:bytes_used{dataset_kind="transient_zone",%s}[10m]),
	      "zone_type", "$1", "zone_name", "oxz_(.+)_[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}"
	    )
	  or
	    label_replace(
	      last_over_time(zfs_dataset:bytes_used{dataset_kind=~"%s",%s}[10m]),
	      "zone_type", "$1", "dataset_kind", "(.*)"
	    )
	)`, hostSledMatchers, zoneDatasetKinds, hostSledMatchers)
}

// resourceTimeseries is a full-width timeseries with a legend table, sorted by
// the first of calcs.
func resourceTimeseries(
	id uint32,
	title, unit string,
	calcs []string,
	targets ...*prometheus.DataqueryBuilder,
) *timeseries.PanelBuilder {
	queries := []cog.Builder[variants.Dataquery]{}
	for _, t := range targets {
		queries = append(queries, t.Range())
	}
	sortBy := map[string]string{"mean": "Mean", "lastNotNull": "Last *"}[calcs[0]]
	panel := timeseries.NewPanelBuilder().
		Id(id).
		Targets(queries).
		Title(title).
		Datasource(promDatasource).
		Height(10).
		Span(24).
		Unit(unit).
		Min(0).
		ColorScheme(dashboard.NewFieldColorBuilder().
			Mode("palette-classic-by-name")).
		ShowPoints("never").
		Legend(common.NewVizLegendOptionsBuilder().
			DisplayMode("table").
			Placement("right").
			ShowLegend(true).
			SortBy(sortBy).
			SortDesc(true).
			Calcs(calcs)).
		Tooltip(common.NewVizTooltipOptionsBuilder().
			Mode("multi").
			Sort("desc").
			HideZeros(true))
	if unit == "percentunit" {
		return panel.Max(1)
	}
	return panel
}

// field is a column of a storage table: a series label, or "Value".
type field struct {
	name, displayName string
}

// storageTable is a full-width table of an instant query's series, sorted by
// value, which is drawn as a gauge.
func storageTable(id uint32, title, expr, unit string, fields []field) *table.PanelBuilder {
	names := []string{}
	index := map[string]interface{}{}
	rename := map[string]interface{}{}
	for i, f := range fields {
		names = append(names, f.name)
		index[f.name] = i
		rename[f.name] = f.displayName
	}
	value := fields[len(fields)-1].displayName
	gauge := map[string]interface{}{"type": "gauge", "mode": "basic", "valueDisplayMode": "text"}
	color := map[string]interface{}{"mode": "fixed", "fixedColor": "blue"}
	config := []dashboard.DynamicConfigValue{
		{Id: "unit", Value: unit},
		{Id: "min", Value: 0},
		{Id: "custom.cellOptions", Value: gauge},
	}
	if unit == "percentunit" {
		color = map[string]interface{}{"mode": "continuous-GrYlRd"}
		config = append(config, dashboard.DynamicConfigValue{Id: "max", Value: 1})
	}
	config = append(config, dashboard.DynamicConfigValue{Id: "color", Value: color})
	return table.NewPanelBuilder().
		Id(id).
		Targets([]cog.Builder[variants.Dataquery]{
			promTarget(expr, "A").Format("table").Instant(),
		}).
		Title(title).
		Datasource(promDatasource).
		Height(10).
		Span(24).
		Transformations([]dashboard.DataTransformerConfig{
			{
				Id: "filterFieldsByName",
				Options: map[string]interface{}{
					"include": map[string]interface{}{"names": names},
				},
			},
			{
				Id: "organize",
				Options: map[string]interface{}{
					"indexByName":  index,
					"renameByName": rename,
				},
			},
		}).
		WithOverride(dashboard.MatcherConfig{Id: "byName", Options: value}, config).
		SortBy([]cog.Builder[common.TableSortByFieldState]{common.NewTableSortByFieldStateBuilder().
			DisplayName(value).
			Desc(true)})
}
