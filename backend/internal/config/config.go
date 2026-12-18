package config

import "os"

type Config struct {
	Port        string
	MongoURI    string
	MongoDBName string
	AIProvider  string
	LLMAPIKey   string
	LLMModel    string
	CORSOrigin  string
}

func Load() Config {
	apiKey := getEnv("GROQ_API_KEY", getEnv("LLM_API_KEY", ""))
	provider := getEnv("AI_PROVIDER", "groq")
	if apiKey == "" {
		provider = "fallback"
	}
	return Config{
		Port:        getEnv("PORT", "8080"),
		MongoURI:    getEnv("MONGODB_URI", "mongodb://localhost:27017"),
		MongoDBName: getEnv("MONGODB_DB", "luxehomedesigner"),
		AIProvider:  provider,
		LLMAPIKey:   apiKey,
		LLMModel:    getEnv("LLM_MODEL", "llama-3.3-70b-versatile"),
		CORSOrigin:  getEnv("CORS_ORIGIN", "*"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
