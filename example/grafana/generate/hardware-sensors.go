package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/cog/variants"
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/stat"
	"github.com/grafana/grafana-foundation-sdk/go/table"
	"github.com/grafana/grafana-foundation-sdk/go/timeseries"
)

var chassisInputDescriptions = []string{
	"Sled hot swap controller",
	"54V hot swap controller",
}

var fanDescriptions = []string{
	"Fan hot swap controller",
	"Fan hot swap controller (east)",
	"Fan hot swap controller (central)",
	"Fan hot swap controller (west)",
	"Fan 0 hot swap controller",
	"Fan 1 hot swap controller",
	"Fan 2 hot swap controller",
	"Fan 3 hot swap controller",
}

const sensorMetrics = "temperature|amd_cpu_tctl|voltage|current|input_voltage|input_current"

func oneOf(values []string) string {
	quoted := make([]string, len(values))
	for i, v := range values {
		quoted[i] = regexp.QuoteMeta(v)
	}
	return "`" + strings.Join(quoted, "|") + "`"
}

const (
	sensorIdentity = "oxide_host, chassis_kind, slot, sensor"
	deviceIdentity = "oxide_host, chassis_kind, slot, component_id"
)

func power(voltage, current, matcher, identity string) string {
	return fmt.Sprintf(
		"max by (%s) (hardware_component:%s{%s}) * max by (%s) (hardware_component:%s{%s})",
		identity, voltage, matcher, identity, current, matcher,
	)
}

func watts(matcher string) string {
	return power("voltage", "current", matcher, sensorIdentity)
}

func HardwareSensors() *dashboard.DashboardBuilder {
	chassis := hostMatcher + ", description=~" + oneOf(
		append(append([]string{}, chassisInputDescriptions...), fanDescriptions...),
	)
	explorer := hostMatcher + `, chassis_kind=~"$chassis_kind", slot=~"$slot"`

	psuInput := power(
		"input_voltage",
		"input_current",
		hostMatcher+`, chassis_kind="power"`,
		deviceIdentity,
	)
	rackInput := fmt.Sprintf("sum(%s)", psuInput)
	errorRate := fmt.Sprintf(
		`max by (oxide_host, chassis_kind, slot, sensor, sensor_kind, error) (rate(hardware_component:sensor_error_count_total{%s, error!="not_present"}[$__rate_interval]))`,
		hostMatcher,
	)
	tempMetric := "hardware_component:temperature"

	return hardwareDashboard("Hardware sensors", "hardware-sensors", tempMetric).
		WithVariable(multiVariable("chassis_kind", tempMetric)).
		WithVariable(multiVariable("slot", tempMetric)).
		WithPanel(singleStat(2, "Input power", rackInput, "watt").Span(12)).
		WithPanel(singleStat(5, "Energy", fmt.Sprintf("sum_over_time((%s)[$__range:1m]) / 60 / 1000", rackInput), "kwatth").Span(12)).
		WithPanel(stackedTimeseries(7, "Power by PSU", []series{
			{fmt.Sprintf("sum by (component_id) (%s)", psuInput), "{{component_id}}"},
		})).
		WithPanel(stackedTimeseries(9, "Power by chassis type", []series{
			{fmt.Sprintf("sum(%s)", watts(chassis+`, chassis_kind="sled"`)), "Sleds"},
			{fmt.Sprintf("sum(%s)", watts(chassis+`, chassis_kind="switch"`)), "Switches"},
		})).
		WithPanel(hardwareTimeseries(23, "Power by chassis", "watt", []series{
			{
				fmt.Sprintf("sum by (chassis_kind, slot) (%s)", watts(chassis)),
				"{{chassis_kind}} {{slot}}",
			},
		})).
		WithPanel(hardwareTimeseries(41, "CPU Tctl by sled", "none", []series{{fmt.Sprintf("max by (slot) (hardware_component:amd_cpu_tctl{%s})", hostMatcher), "sled {{slot}}"}})).
		WithPanel(hardwareTimeseries(62, "Sensor errors", "cps", []series{{fmt.Sprintf("sum by (chassis_kind, sensor_kind, error) (%s)", errorRate), "{{chassis_kind}} {{sensor_kind}} {{error}}"}}).
			Legend(common.NewVizLegendOptionsBuilder().
				DisplayMode("table").
				Placement("right").
				ShowLegend(true).
				SortBy("Mean").
				SortDesc(true).
				Calcs([]string{"mean", "max"}))).
		WithPanel(valueTable(71, "Sensor readings", []string{"chassis_kind", "slot", "component_kind", "description", "sensor", "metric"}, "none", []column{
			{
				"Value",
				fmt.Sprintf(`max by (metric, chassis_kind, slot, component_kind, description, sensor) (label_replace({__name__=~"hardware_component:(%s)", %s}, "metric", "$1", "__name__", "hardware_component:(.*)"))`, sensorMetrics, explorer),
			},
		}))
}

func stackedTimeseries(id uint32, title string, targets []series) *timeseries.PanelBuilder {
	return hardwareTimeseries(id, title, "watt", targets).
		Min(0).
		ColorScheme(dashboard.NewFieldColorBuilder().Mode("palette-classic")).
		Stacking(common.NewStackingConfigBuilder().Mode(common.StackingModeNormal)).
		FillOpacity(40).
		Legend(common.NewVizLegendOptionsBuilder().
			DisplayMode("table").
			Placement("right").
			ShowLegend(true).
			Calcs([]string{"max", "lastNotNull"}))
}

type series struct {
	expr, legend string
}

func hardwareDashboard(title, uid, hostMetric string) *dashboard.DashboardBuilder {
	hostQuery := fmt.Sprintf("label_values(%s, oxide_host)", hostMetric)
	return dashboard.NewDashboardBuilder(title).Time("now-6h", "now").
		Uid(uid).
		Title(title).
		Tags([]string{"hardware"}).
		Editable().
		Tooltip(1).
		WithVariable(dashboard.NewDatasourceVariableBuilder("datasource").
			Name("datasource").
			Type("prometheus").
			Current(dashboard.VariableOption{Text: dashboard.StringOrArrayOfString{String: cog.ToPtr("Prometheus")}, Value: dashboard.StringOrArrayOfString{String: cog.ToPtr("prometheus")}}),
		).
		WithVariable(dashboard.NewQueryVariableBuilder("oxide_host").
			Name("oxide_host").
			Query(dashboard.StringOrMap{Map: map[string]interface{}{"qryType": 1, "query": hostQuery}}).
			Datasource(promDatasource).
			Current(dashboard.VariableOption{Text: dashboard.StringOrArrayOfString{String: cog.ToPtr("")}, Value: dashboard.StringOrArrayOfString{String: cog.ToPtr("")}}).
			Refresh(2).
			Sort(1).
			Definition(hostQuery)).
		Annotation(dashboard.NewAnnotationQueryBuilder().
			Name("Annotations & Alerts").
			Datasource(common.DataSourceRef{Type: cog.ToPtr("grafana"), Uid: cog.ToPtr("-- Grafana --")}).
			Hide(true).
			IconColor("rgba(0, 211, 255, 1)").
			Type("dashboard").
			BuiltIn(1)).
		Preload(false)
}

func singleStat(id uint32, title, expr, unit string) *stat.PanelBuilder {
	return stat.NewPanelBuilder().
		Id(id).
		Targets([]cog.Builder[variants.Dataquery]{promTarget(expr, "A").Instant()}).
		Title(title).
		Datasource(promDatasource).
		Height(4).
		Span(4).
		Unit(unit).
		ColorScheme(dashboard.NewFieldColorBuilder().
			Mode("fixed").
			FixedColor("blue")).
		ColorMode("value").
		GraphMode("none").
		JustifyMode("center").
		Orientation("auto").
		TextMode("auto").
		ReduceOptions(common.NewReduceDataOptionsBuilder().
			Values(false).
			Fields("").
			Calcs([]string{"lastNotNull"}))
}

func hardwareTimeseries(id uint32, title, unit string, targets []series) *timeseries.PanelBuilder {
	queries := []cog.Builder[variants.Dataquery]{}
	for i, s := range targets {
		queries = append(queries, promTarget(s.expr, refId(i)).Range().LegendFormat(s.legend))
	}
	return timeseries.NewPanelBuilder().
		Id(id).
		Targets(queries).
		Title(title).
		Datasource(promDatasource).
		Height(8).
		Span(24).
		Unit(unit).
		ColorScheme(dashboard.NewFieldColorBuilder().
			Mode("palette-classic-by-name")).
		ShowPoints("never").
		Legend(common.NewVizLegendOptionsBuilder().
			DisplayMode("table").
			Placement("right").
			ShowLegend(true).
			SortBy("Last *").
			SortDesc(true).
			Calcs([]string{"max", "lastNotNull"})).
		Tooltip(common.NewVizTooltipOptionsBuilder().
			Mode("multi").
			Sort("desc"))
}

func valueTable(
	id uint32,
	title string,
	labels []string,
	unit string,
	columns []column,
) *table.PanelBuilder {
	targets := []cog.Builder[variants.Dataquery]{}
	index := map[string]interface{}{}
	rename := map[string]interface{}{}
	for i, l := range labels {
		index[l] = i
	}
	for i, c := range columns {
		value := "Value #" + refId(i)
		if len(columns) == 1 {
			value = "Value"
		}
		index[value] = len(labels) + i
		rename[value] = c.name
		targets = append(targets, promTarget(c.expr, refId(i)).Format("table").Instant())
	}
	names := []string{}
	for _, c := range columns {
		names = append(names, regexp.QuoteMeta(c.name))
	}
	return table.NewPanelBuilder().
		Id(id).
		Targets(targets).
		Title(title).
		Datasource(promDatasource).
		Height(10).
		Span(24).
		Transformations([]dashboard.DataTransformerConfig{
			{Id: "merge", Options: map[string]interface{}{}},
			{
				Id: "organize",
				Options: map[string]interface{}{
					"excludeByName": map[string]interface{}{"Time": true},
					"indexByName":   index,
					"renameByName":  rename,
				},
			},
		}).
		WithOverride(dashboard.MatcherConfig{Id: "byRegexp", Options: "^(" + strings.Join(names, "|") + ")$"}, []dashboard.DynamicConfigValue{
			{Id: "unit", Value: unit},
		}).
		SortBy([]cog.Builder[common.TableSortByFieldState]{common.NewTableSortByFieldStateBuilder().
			DisplayName(columns[len(columns)-1].name).
			Desc(true)}).
		Align("auto").
		CellOptions(common.TableAutoCellOptionsOrTableSparklineCellOptionsOrTableBarGaugeCellOptionsOrTableColoredBackgroundCellOptionsOrTableColorTextCellOptionsOrTableImageCellOptionsOrTableDataLinksCellOptionsOrTableActionsCellOptionsOrTableJsonViewCellOptions{TableAutoCellOptions: cog.ToPtr(common.TableAutoCellOptions{Type: "auto"})})
}
