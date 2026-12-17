package main

import (
	"fmt"

	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
)

func QuotaCapacityUtilization() *dashboard.DashboardBuilder {
	builder := capacityDashboard(
		"Quota capacity utilization",
		"quota-capacity-utilization",
		"silo_quota:cpu_capacity",
	).
		WithVariable(multiVariable("silo_name", "silo_quota:cpu_capacity"))

	for i, r := range []struct {
		title, resource, unit string
	}{
		{"CPU", "cpu", "suffix: vCPU"},
		{"Memory", "memory", "bytes"},
		{"Virtual storage", "virtual_storage", "bytes"},
	} {
		id := 1 + 4*uint32(i)
		capacity := siloQuota(r.resource + "_capacity")
		provisioned := siloQuota(r.resource + "_provisioned")
		builder = builder.
			WithRow(dashboard.NewRowBuilder(r.title).Id(id)).
			WithPanel(utilizationTable(id+1, "silo_name", "Silo", []string{"silo_id"}, r.unit, []column{
				{"Capacity", capacity},
				{"Provisioned", provisioned},
				{"Utilization", ratio(provisioned, capacity)},
			}).
				Title("Silo quota utilization").
				Span(14)).
			WithPanel(topBarGauge(id+2, "Top projects by provisioned",
				fmt.Sprintf("sort_desc(topk(10, %s > 0))", projectQuota(r.resource+"_provisioned")),
				"{{silo_name}} / {{project_name}}", r.unit).
				Span(10)).
			WithPanel(utilizationTimeseries(id+3, "Silo quota utilization over time", ratio(provisioned, capacity), "{{silo_name}}").
				WithOverride(dashboard.MatcherConfig{Id: "byValue", Options: map[string]interface{}{"op": "lte", "reducer": "max", "value": 0}}, []dashboard.DynamicConfigValue{
					{
						Id:    "custom.hideFrom",
						Value: map[string]interface{}{"legend": true, "tooltip": true, "viz": true},
					},
				}),
			)
	}
	return builder
}

func siloQuota(metric string) string {
	return namedOrId("silo_quota:"+metric, "silo", "silo_id")
}

func projectQuota(metric string) string {
	return namedOrId("project_quota:"+metric, "project", "silo_name, project_id")
}

func namedOrId(metric, kind, by string) string {
	name, id := kind+"_name", kind+"_id"
	sel := func(op string) string {
		return fmt.Sprintf(`%s{%s,%s%s"",silo_name=~"$silo_name"}`, metric, hostMatcher, name, op)
	}
	return fmt.Sprintf(
		`(max by (%s, %s) (%s) or label_replace(max by (%s) (%s), "%s", "$1", "%s", "(.*)"))`,
		by,
		name,
		sel("!="),
		by,
		sel("="),
		name,
		id,
	)
}
