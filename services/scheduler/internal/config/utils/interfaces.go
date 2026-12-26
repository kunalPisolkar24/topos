package utils

type Source interface {
	Get(key string) (string, bool)
}
