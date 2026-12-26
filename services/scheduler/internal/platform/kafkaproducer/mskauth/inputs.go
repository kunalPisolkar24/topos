package mskauth

import (
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
)

type Options struct {
	Region      string
	Credentials aws.CredentialsProvider
	Now         func() time.Time
	UserAgent   string
}
