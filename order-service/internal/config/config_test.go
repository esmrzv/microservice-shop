package config

import "testing"

func validConfig() Config {
	return Config{
		HTTPPort:        "8080",
		DBName:          "order_db",
		DBUser:          "postgres",
		DBPass:          "test-password",
		DBHost:          "localhost",
		DBPort:          "5432",
		ProductGRPCAddr: "localhost:50051",
		RabbitMQUrl:     "amqp://guest:guest@localhost:5672/",
		JwtSECRET:       "test-secret",
	}
}

func TestConfig_Validate(t *testing.T) {
	config := validConfig()
	if err := config.Validate(); err != nil {
		t.Errorf("Error validating config: %s", err)
	}
}

func TestConfigValidateMissingFields(t *testing.T) {
	tests := []struct {
		name   string
		modify func(cfg *Config)
	}{
		{
			name: "missing HTTPPort",
			modify: func(cfg *Config) {
				cfg.HTTPPort = ""
			},
		},
		{
			name: "missing DBName",
			modify: func(cfg *Config) {
				cfg.DBName = ""
			},
		},
		{
			name: "missing DBUser",
			modify: func(cfg *Config) {
				cfg.DBUser = ""
			},
		},
		{
			name: "missing DBPass",
			modify: func(cfg *Config) {
				cfg.DBPass = ""
			},
		},
		{
			name: "missing DBHost",
			modify: func(cfg *Config) {
				cfg.DBHost = ""
			},
		},
		{
			name: "missing DBPort",
			modify: func(cfg *Config) {
				cfg.DBPort = ""
			},
		},
		{
			name: "missing ProductGRPCAddr",
			modify: func(cfg *Config) {
				cfg.ProductGRPCAddr = ""
			},
		},
		{
			name: "missing RabbitMQUrl",
			modify: func(cfg *Config) {
				cfg.RabbitMQUrl = ""
			},
		},
		{
			name: "missing JwtSecret",
			modify: func(cfg *Config) {
				cfg.JwtSECRET = "   "
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cfg := validConfig()
			test.modify(&cfg)
			if err := cfg.Validate(); err == nil {
				t.Errorf("Error validating config: %s", err)
			}
		})
	}
}
