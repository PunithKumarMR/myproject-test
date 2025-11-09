package main

import (
	"context"
	"fmt"
	"log"

	"myproject/configloader"
	"myproject/login"
)

func main() {
	// 1️⃣ Initialize database manager dynamically from config
	dbm, err := configloader.InitializeFromConfig("config/config.yml")
	if err != nil {
		log.Fatalf("Failed to initialize DB: %v", err)
	}
	defer dbm.Close()

	// 2️⃣ Fetch nodes
	nodes, err := dbm.FetchNodeDetails(context.Background())
	if err != nil {
		log.Fatalf("Failed to fetch nodes: %v", err)
	}
	log.Printf("Fetched %d nodes", len(nodes))

	// 3️⃣ Hardcode the target node IP
	targetIP := "10.106.149.204"

	// Find the node object for the target IP
	var targetNode *configloader.Node
	for _, n := range nodes {
		if n.IPAddress == targetIP {
			targetNode = &n
			break
		}
	}

	if targetNode == nil {
		log.Fatalf("Target node %s not found in DB", targetIP)
	}

	// 4️⃣ Fetch end-node users
	users, err := dbm.FetchEndNodeUsers(context.Background())
	if err != nil {
		log.Fatalf("Failed to fetch end-node users: %v", err)
	}

	// Use specific user "nmcotbh"
	var endUser string
	var endPass string
	for _, u := range users {
		if u.User == "nmcotbh" {
			endUser = u.User
			endPass = u.Passwd
			break
		}
	}

	if endUser == "" {
		log.Fatalf("End-node user 'nmcotbh' not found")
	}

	// 5️⃣ Prepare login config from DB configloader
	loginCfg := login.NewLoginConfigFromConfigLoader(
		login.ProxyConfig{
			IP:       dbm.Config.Login.Proxy.IP,
			User:     dbm.Config.Login.Proxy.User,
			Password: dbm.Config.Login.Proxy.Password,
			Port:     dbm.Config.Login.Proxy.Port,
		},
		login.EndNodeConfig{
			Port:          dbm.Config.Login.EndNode.Port,
			ProxyIP:       dbm.Config.Login.EndNode.ProxyIP,
			LoginTemplate: dbm.Config.Login.EndNode.LoginTemplate,
		},
		targetNode.IPAddress,
		endUser,
		endPass,
	)

	// 6️⃣ Execute hostname command on end-node via proxy
	output, err := login.ExecuteCommandOnEndnode(loginCfg, "hostname")
	if err != nil {
		log.Fatalf("Failed to execute command on endnode: %v", err)
	}

	fmt.Printf("Hostname of target node %s: %s\n", targetIP, string(output))
}

