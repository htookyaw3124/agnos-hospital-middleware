package config

import "os"

// Config holds all application configuration loaded from environment variables.
type Config struct {
	DBHost             string
	DBPort             string
	DBUser             string
	DBPassword         string
	DBName             string
	JWTSecret          string
	ServerPort         string
	HospitalAPIBaseURL string
}

// Load reads configuration from environment variables with sensible defaults
// for local development.
func Load() *Config {
	return &Config{
		DBHost:             getEnv("DB_HOST", "localhost"),
		DBPort:             getEnv("DB_PORT", "5432"),
		DBUser:             getEnv("DB_USER", "postgres"),
		DBPassword:         getEnv("DB_PASSWORD", "postgres"),
		DBName:             getEnv("DB_NAME", "hospital_middleware"),
		JWTSecret:          getEnv("JWT_SECRET", "agnos-dev-secret-key"),
		ServerPort:         getEnv("SERVER_PORT", "8080"),
		// In Docker, the API container calls itself via the service name.
		// Override with HOSPITAL_API_BASE_URL env var to point to a real external HIS.
		HospitalAPIBaseURL: getEnv("HOSPITAL_API_BASE_URL", "http://api:8080/api/hospital-a"),
	}
}

// getEnv returns the value of an environment variable or a default value if not set.
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
