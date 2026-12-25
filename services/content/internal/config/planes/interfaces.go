package planes

type Source interface {
	Get(key string) (string, bool)
}

type Plane interface {
	Fetch() (map[string]string, error)
}
