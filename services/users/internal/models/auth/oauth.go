package auth

type OAuthProfile struct {
	Provider          Provider
	ProviderAccountID string
	Email             string
	EmailVerified     bool
	FirstName         string
	LastName          string
	Name              string
	Image             string
}
