package oauth

import "time"

const (
	googleCertsURL  = "https://www.googleapis.com/oauth2/v3/certs"
	githubUserURL   = "https://api.github.com/user"
	githubEmailURL  = "https://api.github.com/user/emails"
	maxProviderBody = 1 << 20
	providerTimeout = 5 * time.Second
)
