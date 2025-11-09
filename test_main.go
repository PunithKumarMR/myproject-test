package main

import (
	"fmt"
	"log"

	"myproject/configloader"
)

func main() {
	// Load environment variables
	configloader.LoadEnv()

	// Load YAML config
	cfg, err := configloader.LoadYamlWithEnv("config/config.yml")
	if err != nil {
		log.Fatalf("❌ Failed to load config: %v", err)
	}

	// Fetch nodes from DB
	nodes, err := configloader.FetchNodeDetails(cfg)
	if err != nil {
		log.Fatalf("❌ Failed to fetch nodes: %v", err)
	}

	// Print nodes
	fmt.Printf("✅ Fetched %d nodes:\n", len(nodes))
	for _, n := range nodes {
		fmt.Printf(
			"ID=%d, NeID=%s, HostName=%s, IP=%s, Circle=%s, Zabbix=%s, LastUpdated=%s, Status=%s, Automation=%s, IPType=%s\n",
			n.ID, n.NeID, n.HostName, n.IPAddress, n.CircleCode,
			n.ZabbixHostName, n.LastUpdated, n.Status, n.Automation, n.IPType,
		)
	}
}

