package otel

type Config struct {
	Endpoint       string
	LicenseKey     string
	ServiceName    string
	ServiceVersion string
	SampleRatio    float64
	Level          string
}
