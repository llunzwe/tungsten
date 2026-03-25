// Package auth provides OAuth2/OIDC authentication
package auth

import (
	"context"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// OAuth2Config holds OAuth2/OIDC configuration
type OAuth2Config struct {
	ProviderURL  string
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string
}

// OAuth2Service handles OAuth2/OIDC authentication
type OAuth2Service struct {
	config       *OAuth2Config
	provider     *oidc.Provider
	verifier     *oidc.IDTokenVerifier
	oauth2Config *oauth2.Config
}

// UserClaims represents the standard OIDC claims we extract
type UserClaims struct {
	Subject       string   `json:"sub"`
	Email         string   `json:"email"`
	Name          string   `json:"name"`
	GivenName     string   `json:"given_name"`
	FamilyName    string   `json:"family_name"`
	Groups        []string `json:"groups"`
	Roles         []string `json:"roles"`
	EmailVerified bool     `json:"email_verified"`
	Picture       string   `json:"picture"`
}

// NewOAuth2Service creates a new OAuth2/OIDC service
func NewOAuth2Service(ctx context.Context, config *OAuth2Config) (*OAuth2Service, error) {
	provider, err := oidc.NewProvider(ctx, config.ProviderURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create OIDC provider: %w", err)
	}

	// Default scopes
	scopes := []string{oidc.ScopeOpenID, "profile", "email"}
	if len(config.Scopes) > 0 {
		scopes = append(scopes, config.Scopes...)
	}

	oauth2Config := &oauth2.Config{
		ClientID:     config.ClientID,
		ClientSecret: config.ClientSecret,
		RedirectURL:  config.RedirectURL,
		Endpoint:     provider.Endpoint(),
		Scopes:       scopes,
	}

	verifier := provider.Verifier(&oidc.Config{
		ClientID: config.ClientID,
	})

	return &OAuth2Service{
		config:       config,
		provider:     provider,
		verifier:     verifier,
		oauth2Config: oauth2Config,
	}, nil
}

// VerifyToken verifies an ID token and extracts user claims
func (s *OAuth2Service) VerifyToken(ctx context.Context, token string) (*UserClaims, error) {
	idToken, err := s.verifier.Verify(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("token verification failed: %w", err)
	}

	var claims UserClaims
	if err := idToken.Claims(&claims); err != nil {
		return nil, fmt.Errorf("failed to parse claims: %w", err)
	}

	return &claims, nil
}

// VerifyTokenWithRawClaims verifies a token and returns raw claims map
func (s *OAuth2Service) VerifyTokenWithRawClaims(ctx context.Context, token string) (*UserClaims, map[string]interface{}, error) {
	idToken, err := s.verifier.Verify(ctx, token)
	if err != nil {
		return nil, nil, fmt.Errorf("token verification failed: %w", err)
	}

	var claims UserClaims
	if err := idToken.Claims(&claims); err != nil {
		return nil, nil, fmt.Errorf("failed to parse claims: %w", err)
	}

	var rawClaims map[string]interface{}
	if err := idToken.Claims(&rawClaims); err != nil {
		return nil, nil, fmt.Errorf("failed to parse raw claims: %w", err)
	}

	return &claims, rawClaims, nil
}

// GetAuthCodeURL returns the URL to redirect the user for authentication
func (s *OAuth2Service) GetAuthCodeURL(state string, opts ...oauth2.AuthCodeOption) string {
	return s.oauth2Config.AuthCodeURL(state, opts...)
}

// GetAuthCodeURLWithPKCE returns auth URL with PKCE
func (s *OAuth2Service) GetAuthCodeURLWithPKCE(state, codeChallenge string) string {
	return s.oauth2Config.AuthCodeURL(state, oauth2.SetAuthURLParam("code_challenge", codeChallenge),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"))
}

// ExchangeCode exchanges the authorization code for tokens
func (s *OAuth2Service) ExchangeCode(ctx context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error) {
	token, err := s.oauth2Config.Exchange(ctx, code, opts...)
	if err != nil {
		return nil, fmt.Errorf("code exchange failed: %w", err)
	}
	return token, nil
}

// ExchangeCodeWithPKCE exchanges code with PKCE verifier
func (s *OAuth2Service) ExchangeCodeWithPKCE(ctx context.Context, code, codeVerifier string) (*oauth2.Token, error) {
	return s.ExchangeCode(ctx, code, oauth2.SetAuthURLParam("code_verifier", codeVerifier))
}

// ExtractIDToken extracts and verifies the ID token from an oauth2.Token
func (s *OAuth2Service) ExtractIDToken(ctx context.Context, token *oauth2.Token) (*UserClaims, error) {
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		return nil, fmt.Errorf("no id_token in token response")
	}

	return s.VerifyToken(ctx, rawIDToken)
}

// RefreshToken refreshes an access token using a refresh token
func (s *OAuth2Service) RefreshToken(ctx context.Context, refreshToken string) (*oauth2.Token, error) {
	tokenSource := s.oauth2Config.TokenSource(ctx, &oauth2.Token{
		RefreshToken: refreshToken,
	})

	token, err := tokenSource.Token()
	if err != nil {
		return nil, fmt.Errorf("token refresh failed: %w", err)
	}

	return token, nil
}

// GetProvider returns the underlying OIDC provider
func (s *OAuth2Service) GetProvider() *oidc.Provider {
	return s.provider
}

// GetOAuth2Config returns the OAuth2 configuration
func (s *OAuth2Service) GetOAuth2Config() *oauth2.Config {
	return s.oauth2Config
}

// ClaimsKey is the context key for user claims
type ClaimsKey struct{}

// GetClaimsFromContext extracts user claims from context
func GetClaimsFromContext(ctx context.Context) (*UserClaims, bool) {
	claims, ok := ctx.Value(ClaimsKey{}).(*UserClaims)
	return claims, ok
}
