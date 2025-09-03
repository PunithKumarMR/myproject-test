package configloader

import (
	"fmt"
	"io/ioutil"
	"log"
	"os"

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

// Node represents a node record from DB
type Node struct {
	NeID           string
	HostName       string
	IPAddress      string
	CircleCode     string
	ZabbixHostName string
	Status         string
}

// LoadEnv loads environment variables from .env file
func LoadEnv() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("No .env file found, using system environment variables")
	}
}

// LoadYamlWithEnv reads YAML file and replaces ${VAR} with env values
func LoadYamlWithEnv(filepath string) (*DBConfig, error) {
	data, err := ioutil.ReadFile(filepath)
	if err != nil {
		return nil, err
	}

	// Replace ${VAR} with environment variable values
	content := os.ExpandEnv(string(data))

	var cfg struct {
		DB DBConfig `yaml:"db"`
	}

	err = yaml.Unmarshal([]byte(content), &cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal yaml: %v", err)
	}

	return &cfg.DB, nil
}

