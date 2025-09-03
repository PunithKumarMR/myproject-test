package main

import (
    "database/sql"
    "fmt"
    "log"
    "os"

    "github.com/joho/godotenv"
    "github.com/spf13/viper"

    _ "github.com/go-sql-driver/mysql"
)

type DBConfig struct {
    Host string `mapstructure:"host"`
    Port int    `mapstructure:"port"`
    User string `mapstructure:"user"`
    Pass string `mapstructure:"password"`
    Name string `mapstructure:"name"`
}

func loadConfig() (*DBConfig, error) {
    _ = godotenv.Load(".env")

    viper.SetConfigName("config")
    viper.SetConfigType("yaml")
    viper.AddConfigPath("./config")

    if err := viper.ReadInConfig(); err != nil {
        return nil, fmt.Errorf("unable to read config: %w", err)
    }

    for _, key := range []string{"host", "port", "user", "password", "name"} {
        val := viper.GetString("db." + key)
        viper.Set("db."+key, os.ExpandEnv(val))
    }

    var cfg struct {
        DB DBConfig `mapstructure:"db"`
    }
    if err := viper.Unmarshal(&cfg); err != nil {
        return nil, fmt.Errorf("unable to decode config: %w", err)
    }

    return &cfg.DB, nil
}

func main() {
    cfg, err := loadConfig()
    if err != nil {
        log.Fatalf("❌ Failed to load config: %v", err)
    }

    fmt.Println("✅ Loaded DB Config:")
    fmt.Printf(" Host=%s\n Port=%d\n User=%s\n DB=%s\n", cfg.Host, cfg.Port, cfg.User, cfg.Name)

    dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", cfg.User, cfg.Pass, cfg.Host, cfg.Port, cfg.Name)
    db, err := sql.Open("mysql", dsn)
    if err != nil {
        log.Fatalf("❌ Failed to connect to DB: %v", err)
    }
    defer db.Close()

    // Attempt a query directly instead of Ping
    rows, err := db.Query("SELECT * FROM tbl_Live_HealthCheck_Transaction LIMIT 1")
    if err != nil {
        log.Fatalf("❌ Query failed (connection or auth issue): %v", err)
    }
    defer rows.Close()

    columns, _ := rows.Columns()
    if !rows.Next() {
        fmt.Println("ℹ️ No rows found in tbl_Live_HealthCheck_Transaction")
        return
    }

    values := make([]interface{}, len(columns))
    valuePtrs := make([]interface{}, len(columns))
    for i := range values {
        valuePtrs[i] = &values[i]
    }
    if err := rows.Scan(valuePtrs...); err != nil {
        log.Fatalf("❌ Row scan failed: %v", err)
    }

    rowData := make(map[string]interface{})
    for i, col := range columns {
        val := values[i]
        if b, ok := val.([]byte); ok {
            rowData[col] = string(b)
        } else {
            rowData[col] = val
        }
    }
    fmt.Println("📊 Sample row:", rowData)
}

