package main

import (
	"fmt"

	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/cog/variants"
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/stat"
	"github.com/grafana/grafana-foundation-sdk/go/table"
)

const (
	sledMatchers  = hostMatcher + `, sled_serial=~"$sled_serial", sled_provision_policy=~"$sled_provision_policy", sled_cpu_family=~"$sled_cpu_family"`
	sledBy        = "sled_id, sled_serial, sled_provision_policy, sled_cpu_family"
	provisionable = `, sled_provision_policy="provisionable"`
	sledLegend    = "{{sled_serial}}{{policy_note}}"
	poolLegend    = "{{sled_serial}}{{policy_note}} / {{pool}}"
	sledMetric    = "sled_utilization:hardware_threads_capacity"
)

func HardwareCapacityUtilization() *dashboard.DashboardBuilder {
	builder := capacityDashboard(
		"Hardware capacity utilization",
		"hardware-capacity-utilization",
		sledMetric,
	).
		WithVariable(multiVariable("sled_serial", sledMetric)).
		WithVariable(multiVariable("sled_provision_policy", sledMetric)).
		WithVariable(multiVariable("sled_cpu_family", sledMetric)).
		WithRow(dashboard.NewRowBuilder("Quota vs. capacity").Id(1)).
		WithPanel(quotaStat(2, "CPU", "hardware_threads_capacity", "cpu_capacity", "suffix: threads", "suffix: vCPU")).
		WithPanel(quotaStat(3, "Reservoir memory", "reservoir_ram_capacity", "memory_capacity", "bytes", "bytes"))

	for i, r := range []struct {
		title, capacity, capacityName, reserved, unit string
		extra                                         []column
	}{
		{"CPU", "hardware_threads_capacity", "Capacity", "hardware_threads_reserved", "suffix: threads", nil},
		{"Memory", "reservoir_ram_capacity", "Reservoir capacity", "reservoir_ram_reserved", "bytes", []column{{"Physical RAM", sledQuery("physical_ram_capacity")}}},
	} {
		id := 4 + 3*uint32(i)
		utilization := ratio(sledQuery(r.reserved), sledQuery(r.capacity))
		builder = builder.
			WithRow(dashboard.NewRowBuilder(r.title + " capacity and reservations").Id(id)).
			WithPanel(sledTable(id+1, r.unit, append(r.extra,
				column{r.capacityName, sledQuery(r.capacity)},
				column{"Reserved by users", sledQuery(r.reserved)},
				column{"Utilization", utilization},
			))).
			WithPanel(utilizationTimeseries(id+2, "Sled utilization over time", withPolicyNote(utilization), sledLegend))
	}

	reserved := poolsBySled(
		"distributed_volume_reserved",
	) + " + " + poolsBySled(
		"local_disk_reserved",
	)
	allocatable := poolsBySled("total_size") + " - " + poolsBySled("control_plane_buffer")
	poolUtilization := ratio(
		poolQuery("distributed_volume_reserved")+" + "+poolQuery("local_disk_reserved"),
		poolQuery("total_size")+" - "+poolQuery("control_plane_buffer"),
	)
	return builder.
		WithRow(dashboard.NewRowBuilder("Storage capacity and reservations").Id(10)).
		WithPanel(sledTable(11, "bytes", []column{
			{"Capacity", poolsBySled("total_size")},
			{"Control plane buffer", poolsBySled("control_plane_buffer")},
			{"Distributed", poolsBySled("distributed_volume_reserved")},
			{"Local", poolsBySled("local_disk_reserved")},
			{"Utilization", ratio(reserved, allocatable)},
		}).Title("Sled utilization (summed over pools)")).
		WithPanel(topBarGauge(
			12,
			"Top pools by utilization",
			fmt.Sprintf("sort_desc(%s)", withPolicyNote(fmt.Sprintf("topk(12, %s)", poolUtilization))),
			poolLegend,
			"percentunit",
		)).
		WithPanel(utilizationTimeseries(13, "Sled utilization over time", withPolicyNote(ratio(reserved, allocatable)), sledLegend)).
		WithPanel(utilizationTimeseries(
			14,
			"Top pools by utilization over time",
			withPolicyNote(
				fmt.Sprintf(
					"(%s) and on (pool_id) topk(10, max_over_time((%s)[$__range:] @ end()))",
					poolUtilization,
					poolUtilization,
				),
			),
			poolLegend,
		))
}

func sledQuery(metric string) string {
	return fmt.Sprintf("max by (%s) (sled_utilization:%s{%s})", sledBy, metric, sledMatchers)
}

func poolQuery(metric string) string {
	return fmt.Sprintf(
		"max by (%s, pool_id) (zpool_utilization:%s{%s})",
		sledBy,
		metric,
		sledMatchers,
	)
}

func poolsBySled(metric string) string {
	return fmt.Sprintf("sum by (%s) (%s)", sledBy, poolQuery(metric))
}

func siloQuotaTotal(metric string) string {
	return fmt.Sprintf("sum(max by (silo_id) (silo_quota:%s{%s}))", metric, hostMatcher)
}

func provisionableTotal(metric string) string {
	return fmt.Sprintf(
		"sum(max by (sled_id) (sled_utilization:%s{%s%s}))",
		metric,
		hostMatcher,
		provisionable,
	)
}

func withPolicyNote(expr string) string {
	noted := fmt.Sprintf(
		`label_replace(%s, "policy_note", " (non-provisionable)", "sled_provision_policy", "non_provisionable")`,
		expr,
	)
	return fmt.Sprintf(`label_replace(%s, "pool", "$1", "pool_id", "(.{8}).*")`, noted)
}

func sledTable(id uint32, unit string, columns []column) *table.PanelBuilder {
	labeled := []column{}
	for _, c := range columns {
		labeled = append(
			labeled,
			column{
				c.name,
				fmt.Sprintf(
					`label_join(%s, "sled", "", "sled_serial", "policy_note")`,
					withPolicyNote(c.expr),
				),
			},
		)
	}
	return utilizationTable(
		id,
		"sled",
		"Sled",
		[]string{
			"sled_id",
			"sled_serial",
			"sled_provision_policy",
			"sled_cpu_family",
			"policy_note",
		},
		unit,
		labeled,
	).
		Title("Sled utilization")
}

func quotaStat(id uint32, title, hardware, quota, unit, quotaUnit string) *stat.PanelBuilder {
	hw := provisionableTotal(hardware)
	q := siloQuotaTotal(quota)
	targets := []cog.Builder[variants.Dataquery]{}
	for i, t := range []column{
		{"Hardware capacity", hw},
		{"Silo quota capacity", q},
		{"Quota / hardware", ratio(q, hw)},
	} {
		targets = append(targets, promTarget(t.expr, refId(i)).Instant().LegendFormat(t.name))
	}
	return stat.NewPanelBuilder().
		Id(id).
		Targets(targets).
		Title(title).
		Datasource(promDatasource).
		Height(5).
		Span(12).
		Unit(unit).
		ColorScheme(dashboard.NewFieldColorBuilder().
			Mode("fixed").
			FixedColor("blue")).
		WithOverride(dashboard.MatcherConfig{Id: "byName", Options: "Silo quota capacity"}, []dashboard.DynamicConfigValue{
			{Id: "unit", Value: quotaUnit},
		}).
		WithOverride(dashboard.MatcherConfig{Id: "byName", Options: "Quota / hardware"}, []dashboard.DynamicConfigValue{
			{Id: "unit", Value: "percentunit"},
			{Id: "decimals", Value: 1},
			{Id: "color", Value: map[string]interface{}{"mode": "thresholds"}},
			{
				Id: "thresholds",
				Value: map[string]interface{}{"mode": "absolute", "steps": []interface{}{
					map[string]interface{}{"color": "green", "value": 0},
					map[string]interface{}{"color": "orange", "value": 1},
				}},
			},
		}).
		ColorMode("value").
		GraphMode("none").
		JustifyMode("center").
		Orientation("vertical").
		TextMode("value_and_name").
		ReduceOptions(common.NewReduceDataOptionsBuilder().
			Values(false).
			Fields("").
			Calcs([]string{"lastNotNull"}))
}
