package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/grafana/grafana-foundation-sdk/go/bargauge"
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/cog/variants"
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/prometheus"
	"github.com/grafana/grafana-foundation-sdk/go/table"
	"github.com/grafana/grafana-foundation-sdk/go/timeseries"
)

const hostMatcher = `oxide_host="$oxide_host"`

var promDatasource = common.DataSourceRef{
	Type: cog.ToPtr("prometheus"),
	Uid:  cog.ToPtr("${datasource}"),
}

type column struct {
	name, expr string
}

func capacityDashboard(title, uid, hostMetric string) *dashboard.DashboardBuilder {
	hostQuery := fmt.Sprintf("label_values(%s, oxide_host)", hostMetric)
	return dashboard.NewDashboardBuilder(title).Time("now-6h", "now").
		Uid(uid).
		Title(title).
		Tags([]string{"capacity"}).
		Link(dashboard.NewDashboardLinkBuilder("Capacity").
			Type("dashboards").
			Tags([]string{"capacity"}).
			AsDropdown(false).
			IncludeVars(true).
			KeepTime(true)).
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

func multiVariable(label, metric string) *dashboard.QueryVariableBuilder {
	query := fmt.Sprintf("label_values(%s{%s}, %s)", metric, hostMatcher, label)
	return dashboard.NewQueryVariableBuilder(label).
		Name(label).
		Query(dashboard.StringOrMap{Map: map[string]interface{}{"qryType": 1, "query": query}}).
		Datasource(promDatasource).
		Current(dashboard.VariableOption{Text: dashboard.StringOrArrayOfString{ArrayOfString: []string{"All"}}, Value: dashboard.StringOrArrayOfString{ArrayOfString: []string{"$__all"}}}).
		Multi(true).
		Refresh(2).
		Sort(1).
		IncludeAll(true).
		AllValue(".*").
		Definition(query)
}

func promTarget(expr, refId string) *prometheus.DataqueryBuilder {
	return prometheus.NewDataqueryBuilder().
		Datasource(promDatasource).
		EditorMode("code").
		Expr(expr).
		RefId(refId)
}

func ratio(num, den string) string {
	return fmt.Sprintf("(%s) / ((%s) > 0)", num, den)
}

func refId(i int) string {
	return string(rune('A' + i))
}

func utilizationTable(
	id uint32,
	key, keyName string,
	hidden []string,
	unit string,
	columns []column,
) *table.PanelBuilder {
	names := []string{}
	targets := []cog.Builder[variants.Dataquery]{}
	index := map[string]interface{}{key: 0}
	rename := map[string]interface{}{key: keyName}
	for i, c := range columns {
		names = append(names, c.name)
		index["Value #"+refId(i)] = i + 1
		rename["Value #"+refId(i)] = c.name
		targets = append(targets, promTarget(c.expr, refId(i)).Format("table").Instant())
	}
	amounts, utilization := names[:len(names)-1], names[len(names)-1]
	quoted := []string{}
	for _, n := range amounts {
		quoted = append(quoted, regexp.QuoteMeta(n))
	}
	excluded := map[string]interface{}{"Time": true}
	for _, k := range hidden {
		excluded[k] = true
	}
	gauge := map[string]interface{}{"type": "gauge", "mode": "basic", "valueDisplayMode": "text"}
	return table.NewPanelBuilder().
		Id(id).
		Targets(targets).
		Datasource(promDatasource).
		Height(10).
		Span(24).
		Transformations([]dashboard.DataTransformerConfig{
			{Id: "merge", Options: map[string]interface{}{}},
			{
				Id: "organize",
				Options: map[string]interface{}{
					"excludeByName": excluded,
					"indexByName":   index,
					"renameByName":  rename,
				},
			},
		}).
		WithOverride(dashboard.MatcherConfig{Id: "byRegexp", Options: strings.Join(quoted, "|")}, []dashboard.DynamicConfigValue{
			{Id: "unit", Value: unit},
			{Id: "min", Value: 0},
			{Id: "custom.cellOptions", Value: gauge},
			{Id: "color", Value: map[string]interface{}{"mode": "fixed", "fixedColor": "blue"}},
		}).
		WithOverride(dashboard.MatcherConfig{Id: "byName", Options: utilization}, []dashboard.DynamicConfigValue{
			{Id: "unit", Value: "percentunit"},
			{Id: "min", Value: 0},
			{Id: "custom.cellOptions", Value: gauge},
			{Id: "max", Value: 1},
			{Id: "color", Value: map[string]interface{}{"mode": "continuous-GrYlRd"}},
		}).
		SortBy([]cog.Builder[common.TableSortByFieldState]{common.NewTableSortByFieldStateBuilder().
			DisplayName(utilization).
			Desc(true)}).
		Footer(common.NewTableFooterOptionsBuilder().
			Show(true).
			Reducer([]string{"sum"}).
			Fields(amounts).
			CountRows(false)).
		Align("auto").
		CellOptions(common.TableAutoCellOptionsOrTableSparklineCellOptionsOrTableBarGaugeCellOptionsOrTableColoredBackgroundCellOptionsOrTableColorTextCellOptionsOrTableImageCellOptionsOrTableDataLinksCellOptionsOrTableActionsCellOptionsOrTableJsonViewCellOptions{TableAutoCellOptions: cog.ToPtr(common.TableAutoCellOptions{Type: "auto"})})
}

func topBarGauge(id uint32, title, expr, legend, unit string) *bargauge.PanelBuilder {
	panel := bargauge.NewPanelBuilder().
		Id(id).
		Targets([]cog.Builder[variants.Dataquery]{promTarget(expr, "A").Instant().LegendFormat(legend)}).
		Title(title).
		Datasource(promDatasource).
		Height(10).
		Span(24).
		Unit(unit).
		Min(0).
		Thresholds(dashboard.NewThresholdsConfigBuilder().
			Mode("absolute").
			Steps([]dashboard.Threshold{{Value: cog.ToPtr[float64](0), Color: "green"}})).
		DisplayMode("basic").
		ValueMode("color").
		NamePlacement("left").
		Orientation("horizontal").
		ReduceOptions(common.NewReduceDataOptionsBuilder().
			Values(false).
			Fields("").
			Calcs([]string{"lastNotNull"}))
	if unit == "percentunit" {
		return panel.
			Max(1).
			ColorScheme(dashboard.NewFieldColorBuilder().Mode("continuous-GrYlRd")).
			ShowUnfilled(true)
	}
	return panel.
		ColorScheme(dashboard.NewFieldColorBuilder().Mode("fixed").FixedColor("blue")).
		ShowUnfilled(false)
}

func utilizationTimeseries(id uint32, title, expr, legend string) *timeseries.PanelBuilder {
	return timeseries.NewPanelBuilder().
		Id(id).
		Targets([]cog.Builder[variants.Dataquery]{promTarget(expr, "A").Range().LegendFormat(legend)}).
		Title(title).
		Datasource(promDatasource).
		Height(8).
		Span(24).
		Unit("percentunit").
		Min(0).
		Max(1).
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
