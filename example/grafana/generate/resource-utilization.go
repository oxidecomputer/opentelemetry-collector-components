package main

import (
	"fmt"

	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/cog/variants"
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/prometheus"
	"github.com/grafana/grafana-foundation-sdk/go/timeseries"
)

func ResourceUtilization() *dashboard.DashboardBuilder {
	builder := dashboard.NewDashboardBuilder("Resource utilization").Time("now-1h", "now").
		Uid("resource-utilization").
		Title("Resource utilization").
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
			dashboard.NewQueryVariableBuilder("silo_name").
				Name("silo_name").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"qryType": 1, "query": "label_values(virtual_machine:check_total{oxide_host=\"$oxide_host\"},silo_name)"}}).
				Datasource(promDatasource).
				Current(dashboard.VariableOption{Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("All")}, Value: dashboard.StringOrArrayOfString{ArrayOfString: []string{"$__all"}}}).
				Multi(true).
				Refresh(2).
				IncludeAll(true).
				AllValue(".*").
				Definition("label_values(virtual_machine:check_total{oxide_host=\"$oxide_host\"},silo_name)"),
			dashboard.NewQueryVariableBuilder("project_name").
				Name("project_name").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"query": "label_values(virtual_machine:check_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\"},project_name)", "qryType": 1}}).
				Datasource(promDatasource).
				Current(dashboard.VariableOption{Text: dashboard.StringOrArrayOfString{String: cog.ToPtr[string]("All")}, Value: dashboard.StringOrArrayOfString{ArrayOfString: []string{"$__all"}}}).
				Multi(true).
				Refresh(2).
				IncludeAll(true).
				AllValue(".*").
				Definition("label_values(virtual_machine:check_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\"},project_name)"),
			dashboard.NewQueryVariableBuilder("instance_id").
				Name("instance_id").
				Query(dashboard.StringOrMap{Map: map[string]interface{}{"qryType": 1, "query": "label_values(virtual_machine:check_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\"},instance_id)"}}).
				Datasource(promDatasource).
				Current(dashboard.VariableOption{Text: dashboard.StringOrArrayOfString{ArrayOfString: []string{"All"}}, Value: dashboard.StringOrArrayOfString{ArrayOfString: []string{"$__all"}}}).
				Multi(true).
				Refresh(2).
				IncludeAll(true).
				AllValue(".*").
				Definition("label_values(virtual_machine:check_total{oxide_host=\"$oxide_host\", silo_name=~\"$silo_name\", project_name=~\"$project_name\"},instance_id)"),
		}).
		WithRow(dashboard.NewRowBuilder("CPU").
			Title("CPU").
			Id(1)).
		WithPanel(cpuPanel(2, "CPU % use by silo", "oxide_host, silo_name", "{{silo_name}}")).
		WithPanel(cpuPanel(3, "Top CPU % use by instance", "oxide_host, silo_name, project_name, instance_id", "{{instance_id}}"))
	disk := dashboard.NewRowBuilder("Disk").
		Collapsed(true).
		Title("Disk").
		Id(4)
	for i, m := range []resourceMetric{
		{"virtual_disk:reads_total", "Disk reads", "rps"},
		{"virtual_disk:writes_total", "Disk writes", "wps"},
		{"virtual_disk:flushes_total", "Disk flushes", "ops"},
	} {
		disk = withSiloAndInstance(disk, 5+2*uint32(i), m, "attached_instance_id")
	}
	network := dashboard.NewRowBuilder("Network").
		Collapsed(true).
		Title("Network").
		Id(11)
	for i, m := range []resourceMetric{
		{"instance_network_interface:bytes_sent_total", "Bytes sent", "Bps"},
		{"instance_network_interface:bytes_received_total", "Bytes received", "Bps"},
		{"instance_network_interface:packets_sent_total", "Packets sent", "pps"},
		{"instance_network_interface:packets_received_total", "Packets received", "pps"},
		{"instance_network_interface:packets_dropped_total", "Packets dropped", "pps"},
	} {
		network = withSiloAndInstance(network, 12+2*uint32(i), m, "instance_id")
	}
	return builder.
		WithRow(disk).
		WithRow(network)
}

type resourceMetric struct {
	name, title, unit string
}

func withSiloAndInstance(
	row *dashboard.RowBuilder,
	id uint32,
	m resourceMetric,
	instanceLabel string,
) *dashboard.RowBuilder {
	expr := func(by string) string {
		return fmt.Sprintf(`
			sum by (%s) (
			  rate(
			    %s{%s=~"$instance_id",oxide_host="$oxide_host",project_name=~"$project_name",silo_name=~"$silo_name"}[$__rate_interval]
			  )
			)
		`, by, m.name, instanceLabel)
	}
	return row.
		WithPanel(resourcePanel(id, m.title+" by silo", m.unit, "{{silo_name}}", expr("oxide_host, silo_name"))).
		WithPanel(resourcePanel(id+1, m.title+" by instance", m.unit, "{{"+instanceLabel+"}}", expr("oxide_host, silo_name, "+instanceLabel)))
}

func cpuPanel(id uint32, title, by, legend string) *timeseries.PanelBuilder {
	return resourcePanel(id, title, "percentunit", legend, fmt.Sprintf(`
		  1
		-
		  (
		      sum by (%[1]s) (
		        rate(
		          virtual_machine:vcpu_usage_total{instance_id=~"$instance_id",oxide_host="$oxide_host",project_name=~"$project_name",silo_name=~"$silo_name",state="idle"}[$__rate_interval]
		        )
		      )
		    /
		      sum by (%[1]s) (
		        rate(
		          virtual_machine:vcpu_usage_total{instance_id=~"$instance_id",oxide_host="$oxide_host",project_name=~"$project_name",silo_name=~"$silo_name"}[$__rate_interval]
		        )
		      )
		  )
	`, by)).
		Thresholds(dashboard.NewThresholdsConfigBuilder().
			Mode("absolute").
			Steps([]dashboard.Threshold{{Color: "green"},
				{Value: cog.ToPtr[float64](0.8), Color: "red"}}))
}

func resourcePanel(id uint32, title, unit, legend, expr string) *timeseries.PanelBuilder {
	return timeseries.NewPanelBuilder().
		Id(id).
		Targets([]cog.Builder[variants.Dataquery]{prometheus.NewDataqueryBuilder().
			Datasource(promDatasource).
			EditorMode("code").
			Expr(expr).
			LegendFormat(legend)}).
		Title(title).
		Datasource(promDatasource).
		Height(8).
		Unit(unit).
		Legend(common.NewVizLegendOptionsBuilder().
			ShowLegend(true)).
		Tooltip(common.NewVizTooltipOptionsBuilder().
			Mode("multi").
			Sort("desc"))
}
