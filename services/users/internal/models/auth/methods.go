package auth

func (p Provider) Valid() bool {
	return p == ProviderCredential || p == ProviderGoogle || p == ProviderGitHub
}

func (p Provider) IsOAuth() bool {
	return p == ProviderGoogle || p == ProviderGitHub
}
