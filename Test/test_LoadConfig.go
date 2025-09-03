package main

import (
    "fmt"
    "log"

    "myproject/configloader" // import path = module name + folder
)

func main() {
    // Step 1: Load .env
    configloader.LoadEnv()

    // Step 2: Load YAML config
    dbCfg, err := configloader.LoadYamlWithEnv("../config/config.yml")
    if err != nil {
        log.Fatalf("Failed to load YAML config: %v", err)
    }

    // Step 3: Print DB config to verify
    fmt.Println("====== DB Configuration ======")
    fmt.Printf("Host: %s\n", dbCfg.Host)
    fmt.Printf("Port: %d\n", dbCfg.Port)
    fmt.Printf("User: %s\n", dbCfg.User)
    fmt.Printf("Pass: %s\n", dbCfg.Pass)
    fmt.Printf("DB Name: %s\n", dbCfg.Name)
    fmt.Println("================================")
}

