package config

import "os"

type Config struct {
	Port      string
	AdminPort string
	PublicURL string
	DBPath    string
	DataPath  string
}

func Load() *Config {
	return &Config{
		Port:      getenv("PORT", "8082"),
		AdminPort: getenv("ADMIN_PORT", "8083"),
		PublicURL: os.Getenv("PUBLIC_URL"),
		DBPath:    getenv("DB_PATH", "/app/data/assets.db"),
		DataPath:  getenv("DATA_PATH", "/app/data"),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
