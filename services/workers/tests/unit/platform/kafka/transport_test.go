package kafka_test

import (
	"context"
	"crypto/tls"
	"testing"

	"github.com/segmentio/kafka-go/sasl"

	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/kafka"
)

type stubMechanism struct{}

func (stubMechanism) Name() string { return "STUB" }

func (stubMechanism) Start(context.Context) (sasl.StateMachine, []byte, error) {
	return stubSession{}, nil, nil
}

type stubSession struct{}

func (stubSession) Next(context.Context, []byte) (bool, []byte, error) { return true, nil, nil }

func TestTransportPlainIsNil(t *testing.T) {
	for _, auth := range []string{"", kafka.AuthPlain} {
		transport, err := kafka.NewTransport(kafka.TransportDependencies{Auth: auth})
		if err != nil || transport != nil {
			t.Fatalf("auth %q: transport = %+v, err = %v, want nil/nil", auth, transport, err)
		}
		dialer, err := kafka.NewDialer(kafka.TransportDependencies{Auth: auth})
		if err != nil || dialer != nil {
			t.Fatalf("auth %q: dialer = %+v, err = %v, want nil/nil", auth, dialer, err)
		}
	}
}

func TestTransportIAMRequiresMechanism(t *testing.T) {
	if _, err := kafka.NewTransport(kafka.TransportDependencies{Auth: kafka.AuthIAM}); err == nil {
		t.Fatal("iam without a mechanism must fail")
	}
	if _, err := kafka.NewDialer(kafka.TransportDependencies{Auth: kafka.AuthIAM}); err == nil {
		t.Fatal("iam dialer without a mechanism must fail")
	}
	if _, err := kafka.NewTransport(kafka.TransportDependencies{Auth: "oauth"}); err == nil {
		t.Fatal("unsupported auth must fail")
	}
}

func TestTransportIAMBuildsTLSAndSASL(t *testing.T) {
	deps := kafka.TransportDependencies{Auth: kafka.AuthIAM, SASLMechanism: stubMechanism{}}
	transport, err := kafka.NewTransport(deps)
	if err != nil {
		t.Fatal(err)
	}
	if transport.TLS == nil || transport.TLS.MinVersion != tls.VersionTLS12 {
		t.Fatalf("transport TLS = %+v, want TLS 1.2 minimum", transport.TLS)
	}
	if transport.SASL == nil || transport.SASL.Name() != "STUB" {
		t.Fatalf("transport SASL = %+v, want stub mechanism", transport.SASL)
	}
	dialer, err := kafka.NewDialer(deps)
	if err != nil {
		t.Fatal(err)
	}
	if dialer.TLS == nil || dialer.TLS.MinVersion != tls.VersionTLS12 || dialer.SASLMechanism == nil {
		t.Fatalf("dialer = %+v, want TLS 1.2 + SASL mechanism", dialer)
	}
}
