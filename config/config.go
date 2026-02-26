package config

import "os"

// Config holds application configuration. Values can be overridden by environment variables.
type Config struct {
	Port              string
	FirebaseProject   string
	StorageBucket     string
	CredentialsPath   string
}

// Load returns config from environment variables. No secrets or project IDs are hardcoded.
func Load() *Config {
	return &Config{
		Port:              getEnv("PORT", "8080"),
		FirebaseProject:   os.Getenv("FIREBASE_PROJECT"),
		StorageBucket:     os.Getenv("STORAGE_BUCKET"),
		CredentialsPath:   getEnv("CREDENTIALS_PATH", "service-account.json"),
	}
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
