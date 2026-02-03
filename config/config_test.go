package config

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

var testConfig = Config{
	DB: DBConfig{
		Host:     "localhost",
		Port:     "5432",
		User:     "user",
		Password: "password",
		DBName:   "testdb",
	},
	Server: ServerConfig{
		Port: "8080",
	},
	Coupons: CouponConfig{
		Dir: "/tmp/coupons",
	},
}

func TestLoadFromFile(t *testing.T) {
	expected := &testConfig

	content, err := json.Marshal(expected)
	if err != nil {
		t.Fatalf("Failed to marshal expected config: %v", err)
	}

	filePath := "test_config.json"
	if err := os.WriteFile(filePath, content, 0644); err != nil {
		t.Fatalf("Failed to create test config file: %v", err)
	}
	defer os.Remove(filePath)

	actual, err := LoadFromFile(filePath)
	if err != nil {
		t.Fatalf("LoadFromFile failed: %v", err)
	}
	assert.Equal(t, expected, actual)
}

func TestGetConnectionString(t *testing.T) {
	expected := "host=localhost port=5432 user=user password=password dbname=testdb sslmode=disable"
	actual := GetConnectionString(&testConfig)

	assert.Equal(t, expected, actual)
}
