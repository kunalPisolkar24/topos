package auth

type OAuthProfile struct {
	Provider          Provider
	ProviderAccountID string
	Email             string
	EmailVerified     bool
	FirstName         string
	LastName          string
	Name              string
	AvatarURL         string
	// Username is the provider login (GitHub); empty when the provider has none (Google).
	Username string
}
