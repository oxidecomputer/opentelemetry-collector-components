package main

import (
	"fmt"

	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/table"
)

const (
	switchTableMatchers = hostMatcher + `, table=~"$table"`
	switchTableBy       = "switch_slot, table"
	switchTableLegend   = "switch {{switch_slot}} / {{table}}"
	switchTableMetric   = "switch_table:capacity"
)

func NetworkCapacityUtilization() *dashboard.DashboardBuilder {
	utilization := ratio(switchTableQuery("occupancy"), switchTableQuery("capacity"))
	return capacityDashboard(
		"Network capacity utilization",
		"network-capacity-utilization",
		switchTableMetric,
	).
		WithVariable(multiVariable("table", switchTableMetric)).
		WithRow(dashboard.NewRowBuilder("Switch table capacity and occupancy").Id(1)).
		WithPanel(switchTableTable(2, []column{
			{"Capacity", switchTableQuery("capacity")},
			{"Occupancy", switchTableQuery("occupancy")},
			{"Utilization", utilization},
		})).
		WithPanel(utilizationTimeseries(3, "Switch table utilization over time", utilization, switchTableLegend))
}

func switchTableQuery(metric string) string {
	return fmt.Sprintf(
		"max by (%s) (switch_table:%s{%s})",
		switchTableBy,
		metric,
		switchTableMatchers,
	)
}

func switchTableTable(id uint32, columns []column) *table.PanelBuilder {
	labeled := []column{}
	for _, c := range columns {
		labeled = append(
			labeled,
			column{
				c.name,
				fmt.Sprintf(
					`label_join(%s, "switch_table", " / ", "switch_slot", "table")`,
					c.expr,
				),
			},
		)
	}
	return utilizationTable(
		id,
		"switch_table",
		"Switch / table",
		[]string{"switch_slot", "table"},
		"none",
		labeled,
	).
		Title("Switch table utilization").
		Footer(common.NewTableFooterOptionsBuilder().Show(false))
}
