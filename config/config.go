package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	DB      DBConfig     `json:"db"`
	Server  ServerConfig `json:"server"`
	Coupons CouponConfig `json:"coupons"`
}

type DBConfig struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	DBName   string `json:"dbname"`
}

type ServerConfig struct {
	Port string `json:"port"`
}

type CouponConfig struct {
	Dir       string `json:"dir"`
	BadgerDir string `json:"badgerDir"`
}

func LoadFromFile(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var config Config
	if err := json.NewDecoder(file).Decode(&config); err != nil {
		return nil, err
	}
	return &config, nil
}

func GetConnectionString(config *Config) string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		config.DB.Host, config.DB.Port, config.DB.User, config.DB.Password, config.DB.DBName)
}
