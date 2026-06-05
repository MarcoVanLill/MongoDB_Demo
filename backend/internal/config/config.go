package config

import "os"

type Config struct {
	Port           string
	MongoURI       string
	DatabaseName   string
	CollectionName string
	AllowedOrigin  string
}

func Load() Config {
	// Centralize runtime settings so the rest of the app can stay focused on behavior.
	return Config{
		Port:           getEnv("PORT", "8080"),
		MongoURI:       getEnv("MONGO_URI", "mongodb://localhost:27017"),
		DatabaseName:   getEnv("MONGO_DATABASE", "student_management_demo"),
		CollectionName: getEnv("MONGO_COLLECTION", "students"),
		AllowedOrigin:  getEnv("ALLOWED_ORIGIN", "http://localhost:5173"),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
