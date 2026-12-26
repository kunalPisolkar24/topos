package mskauth

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/segmentio/kafka-go/sasl"
)

type Mechanism struct {
	region      string
	credentials aws.CredentialsProvider
	now         func() time.Time
	userAgent   string
}

var _ sasl.Mechanism = (*Mechanism)(nil)

func New(ctx context.Context) (*Mechanism, error) {
	cfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("mskauth: load aws config: %w", err)
	}
	return NewWithOptions(Options{Region: cfg.Region, Credentials: cfg.Credentials})
}

func NewWithOptions(opts Options) (*Mechanism, error) {
	if opts.Region == "" {
		return nil, fmt.Errorf("mskauth: aws region is required")
	}
	if opts.Credentials == nil {
		return nil, fmt.Errorf("mskauth: credentials provider is required")
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	userAgent := opts.UserAgent
	if userAgent == "" {
		userAgent = defaultUserAgent()
	}
	return &Mechanism{
		region:      opts.Region,
		credentials: opts.Credentials,
		now:         now,
		userAgent:   userAgent,
	}, nil
}

func defaultUserAgent() string {
	hostname, err := os.Hostname()
	if err != nil || hostname == "" {
		hostname = "unknown"
	}
	return fmt.Sprintf("topos-scheduler/%s/%s", runtime.Version(), hostname)
}

func (m *Mechanism) Name() string { return mechanismName }

func (m *Mechanism) Start(ctx context.Context) (sasl.StateMachine, []byte, error) {
	metadata := sasl.MetadataFromContext(ctx)
	if metadata == nil || metadata.Host == "" {
		return nil, nil, fmt.Errorf("mskauth: broker host missing from sasl metadata")
	}
	credentials, err := m.credentials.Retrieve(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("mskauth: retrieve credentials: %w", err)
	}
	challenge := buildChallenge(credentials, metadata.Host, m.region, m.now().UTC(), m.userAgent)
	return session{}, challenge, nil
}

type session struct{}

func (session) Next(_ context.Context, response []byte) (bool, []byte, error) {
	if len(response) == 0 {
		return false, nil, errors.New("mskauth: empty challenge response")
	}
	return true, nil, nil
}
