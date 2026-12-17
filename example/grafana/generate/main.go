package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"

	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatalf("usage: %s OUTPUT_DIR", os.Args[0])
	}
	out := os.Args[1]
	all := map[string]*dashboard.DashboardBuilder{
		"audit-logs":                    AuditLogs(),
		"collection-pipeline-health":    CollectionPipelineHealth(),
		"hardware-capacity-utilization": HardwareCapacityUtilization(),
		"hardware-sensors":              HardwareSensors(),
		"http-metrics":                  HttpMetrics(),
		"internal-resource-utilization": InternalResourceUtilization(),
		"network-capacity-utilization":  NetworkCapacityUtilization(),
		"quota-capacity-utilization":    QuotaCapacityUtilization(),
		"resource-utilization":          ResourceUtilization(),
	}
	for name, builder := range all {
		dash, err := builder.Build()
		if err != nil {
			log.Fatalf("building %s: %v", name, err)
		}
		raw, err := json.MarshalIndent(dash, "", "  ")
		if err != nil {
			log.Fatalf("encoding %s: %v", name, err)
		}
		if err := os.WriteFile(
			filepath.Join(out, name+".json"),
			append(raw, '\n'),
			0o644,
		); err != nil {
			log.Fatalf("writing %s: %v", name, err)
		}
	}
}
