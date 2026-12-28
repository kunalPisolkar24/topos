package kafka

import (
	"crypto/tls"
	"fmt"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl"
)

func NewTransport(deps TransportDependencies) (*kafka.Transport, error) {
	mechanism, err := mechanismOf(deps)
	if err != nil {
		return nil, err
	}
	if mechanism == nil {
		return nil, nil
	}
	return &kafka.Transport{
		TLS:  &tls.Config{MinVersion: tls.VersionTLS12},
		SASL: mechanism,
	}, nil
}

func NewDialer(deps TransportDependencies) (*kafka.Dialer, error) {
	mechanism, err := mechanismOf(deps)
	if err != nil {
		return nil, err
	}
	if mechanism == nil {
		return nil, nil
	}
	return &kafka.Dialer{
		TLS:           &tls.Config{MinVersion: tls.VersionTLS12},
		SASLMechanism: mechanism,
	}, nil
}

func mechanismOf(deps TransportDependencies) (sasl.Mechanism, error) {
	switch deps.Auth {
	case "", AuthPlain:
		return nil, nil
	case AuthIAM:
		if deps.SASLMechanism == nil {
			return nil, fmt.Errorf("kafka: auth %q requires a SASL mechanism", deps.Auth)
		}
		return deps.SASLMechanism, nil
	default:
		return nil, fmt.Errorf("kafka: unsupported auth mode %q", deps.Auth)
	}
}
