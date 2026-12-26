package otel

type Config struct {
	Endpoint       string
	LicenseKey     string
	ServiceName    string
	ServiceVersion string
	Environment    string
	SampleRatio    float64
	Level          string
}
