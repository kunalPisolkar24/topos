// Package planes holds the plane sources and the Source contract.
package planes

// Source is a plane string lookup; absence is a normal result, never an error.
type Source interface {
	Get(key string) (string, bool)
}

// Plane is a prod plane reader the adapters satisfy structurally.
type Plane interface {
	Fetch() (map[string]string, error)
}
