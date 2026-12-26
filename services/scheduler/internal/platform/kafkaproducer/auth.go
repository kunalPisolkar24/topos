package kafkaproducer

import (
	"crypto/tls"
	"fmt"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl"
)

func buildTransport(auth Auth, mechanism sasl.Mechanism) (*kafka.Transport, error) {
	switch auth {
	case "", AuthPlain:
		return nil, nil
	case AuthIAM:
		if mechanism == nil {
			return nil, fmt.Errorf("kafka: auth %q requires a SASL mechanism", auth)
		}
		return &kafka.Transport{
			TLS:  &tls.Config{MinVersion: tls.VersionTLS12},
			SASL: mechanism,
		}, nil
	default:
		return nil, fmt.Errorf("kafka: unsupported auth mode %q", auth)
	}
}
