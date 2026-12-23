package config_test

type mapSource map[string]string

func (m mapSource) Get(key string) (string, bool) {
	value, ok := m[key]
	return value, ok
}

func baseSource() mapSource {
	return mapSource{
		"DATABASE_URL":     "postgresql://users:local-dev-password-16-chars@localhost:5432/users_db?sslmode=disable",
		"REDIS_ENDPOINT":   "redis://localhost:6379",
		"API_KEY":          "local-dev-api-key-16-chars",
		"GOOGLE_CLIENT_ID": "local-dev-google-client-id",
	}
}
