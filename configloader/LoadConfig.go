package configloader

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

// DBConfig holds database connection info
type DBConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	User string `yaml:"user"`
	Pass string `yaml:"password"`
	Name string `yaml:"name"`
}

// Queries holds SQL queries
type Queries struct {
	FetchNodes string `yaml:"fetch_nodes"`
	FetchUsers string `yaml:"fetch_niam_users"`
}

// ProxyLoginConfig maps proxy section
type ProxyLoginConfig struct {
	IP       string `yaml:"ip"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Port     int    `yaml:"port"`
}

// EndNodeLoginConfig maps endnode section
type EndNodeLoginConfig struct {
	Port          int    `yaml:"port"`
	ProxyIP       string `yaml:"proxy_ip"`
	LoginTemplate string `yaml:"login_template"`
}

// LoginConfig maps the login section in YAML
type LoginConfig struct {
	Proxy   ProxyLoginConfig   `yaml:"proxy"`
	EndNode EndNodeLoginConfig `yaml:"endnode"`
}

// Config holds application configuration
type Config struct {
	DB      DBConfig    `yaml:"db"`
	Queries Queries     `yaml:"queries"`
	Login   LoginConfig `yaml:"login"`
}

// Node represents a row from tbl_autodiscovery_HealthCheck_IBM
type Node struct {
	ID             int
	NeID           string
	HostName       string
	IPAddress      string
	CircleCode     string
	ZabbixHostName string
	LastUpdated    string
	Status         string
	Automation     string
	IPType         string
}

// EndNodeUser represents an end node user
type EndNodeUser struct {
	User   string
	Passwd string
}

// DBManager manages database connections and operations
type DBManager struct {
	DB     *sql.DB
	Config *Config
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.DB.Host == "" {
		return errors.New("database host is required")
	}
	if c.DB.User == "" {
		return errors.New("database user is required")
	}
	if c.DB.Name == "" {
		return errors.New("database name is required")
	}
	if c.DB.Port <= 0 {
		return errors.New("database port must be positive")
	}
	if c.Queries.FetchNodes == "" {
		return errors.New("fetch_nodes query is required")
	}
	if c.Queries.FetchUsers == "" {
		return errors.New("fetch_users query is required")
	}
	return nil
}

// LoadEnv loads environment variables from .env file
func LoadEnv() error {
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("No .env file found, using system environment variables")
		return err
	}
	return nil
}

// LoadYamlWithEnv reads YAML file and replaces ${VAR} with env values
func LoadYamlWithEnv(filepath string) (*Config, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", filepath, err)
	}

	// Replace ${VAR} with environment variable values
	content := os.ExpandEnv(string(data))

	var cfg Config
	err = yaml.Unmarshal([]byte(content), &cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal yaml: %w", err)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &cfg, nil
}

// NewDBManager creates a new database manager with connection pooling
func NewDBManager(cfg *Config) (*DBManager, error) {
	if cfg == nil {
		return nil, errors.New("config cannot be nil")
	}

	// Build DSN (Data Source Name): user:pass@tcp(host:port)/dbname
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DB.User, cfg.DB.Pass, cfg.DB.Host, cfg.DB.Port, cfg.DB.Name)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)

	// Test the connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Printf("Successfully connected to database %s:%d", cfg.DB.Host, cfg.DB.Port)

	return &DBManager{
		DB:     db,
		Config: cfg,
	}, nil
}

// Close closes the database connection
func (dm *DBManager) Close() error {
	if dm.DB != nil {
		return dm.DB.Close()
	}
	return nil
}

// executeQuery executes a query with context and timeout
func (dm *DBManager) executeQuery(ctx context.Context, query string) (*sql.Rows, error) {
	log.Printf("Executing query: %s", query)

	rows, err := dm.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	return rows, nil
}

// FetchNodeDetails fetches all nodes from the database
func (dm *DBManager) FetchNodeDetails(ctx context.Context) ([]Node, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	// Add timeout if not already set
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
	}

	rows, err := dm.executeQuery(ctx, dm.Config.Queries.FetchNodes)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nodes []Node
	for rows.Next() {
		var n Node
		err := rows.Scan(
			&n.ID, &n.NeID, &n.HostName, &n.IPAddress,
			&n.CircleCode, &n.ZabbixHostName, &n.LastUpdated,
			&n.Status, &n.Automation, &n.IPType,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		nodes = append(nodes, n)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	log.Printf("Fetched %d nodes", len(nodes))
	return nodes, nil
}

// FetchEndNodeUsers fetches all end node users from the database
func (dm *DBManager) FetchEndNodeUsers(ctx context.Context) ([]EndNodeUser, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	// Add timeout if not already set
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
	}

	rows, err := dm.executeQuery(ctx, dm.Config.Queries.FetchUsers)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []EndNodeUser
	for rows.Next() {
		var u EndNodeUser
		if err := rows.Scan(&u.User, &u.Passwd); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	log.Printf("Fetched %d endnode users", len(users))
	return users, nil
}

// InitializeFromConfig loads config and creates a database manager
func InitializeFromConfig(configPath string) (*DBManager, error) {
	// Load environment variables
	LoadEnv()

	// Load configuration
	cfg, err := LoadYamlWithEnv(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	// Create database manager
	dbManager, err := NewDBManager(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create database manager: %w", err)
	}

	return dbManager, nil
}

