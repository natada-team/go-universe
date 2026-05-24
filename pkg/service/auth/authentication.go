package authsvc

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jwt"
)

type Authentication[TAccessTokenCustomClaims any, TRefreshTokenCustomClaims any] interface {
	VerifyAccessToken(ctx context.Context, accessToken string) (*AuthenticationJWTClaims[TAccessTokenCustomClaims], error)
	VerifyRefreshToken(ctx context.Context, refreshToken string) (*AuthenticationJWTClaims[TRefreshTokenCustomClaims], error)
	GenerateToken(ctx context.Context, subject string, accessTokenCustomClaims TAccessTokenCustomClaims, refreshTokenCustomClaims TRefreshTokenCustomClaims) (accessToken string, refreshToken string, err error)
	GenerateTokenWithScopes(ctx context.Context, subject string, scopes string, accessTokenCustomClaims TAccessTokenCustomClaims, refreshTokenCustomClaims TRefreshTokenCustomClaims) (accessToken string, refreshToken string, err error)
	RefreshToken(ctx context.Context, subject string, refreshToken string, accessTokenCustomClaims TAccessTokenCustomClaims, refreshTokenClaims TRefreshTokenCustomClaims) (newAccessToken string, newRefreshToken string, err error)
}

type AuthenticationModule[TAccessTokenCustomClaims any, TRefreshTokenCustomClaims any] struct {
	jwkSet                        jwk.Set
	jwkPrivateKey                 jwk.Key
	jwkPublicKey                  jwk.Key
	accessTokenExpirationMinutes  int
	refreshTokenExpirationMinutes int
}

type AuthenticationOpts struct {
	AccessTokenExpirationMinutes  int
	RefreshTokenExpirationMinutes int
	JWKSFilePath                  string
}

func NewAuthentication[TAccessTokenCustomClaims any, TRefreshTokenCustomClaims any](opts AuthenticationOpts) (Authentication[TAccessTokenCustomClaims, TRefreshTokenCustomClaims], error) {
	m := &AuthenticationModule[TAccessTokenCustomClaims, TRefreshTokenCustomClaims]{
		accessTokenExpirationMinutes:  opts.AccessTokenExpirationMinutes,
		refreshTokenExpirationMinutes: opts.RefreshTokenExpirationMinutes,
	}

	jwks, err := os.ReadFile(opts.JWKSFilePath)
	if err != nil {
		return nil, err
	}

	jkwSet, err := jwk.Parse(jwks)
	if err != nil {
		return nil, fmt.Errorf("failed to parse JWK: %s\n", err)
	}

	m.jwkSet = jkwSet

	privateKey, ok := jkwSet.Key(0)
	if !ok {
		return nil, fmt.Errorf("failed to get private key in the jwk key set")
	}
	m.jwkPrivateKey = privateKey

	publicKey, err := privateKey.PublicKey()
	if err != nil {
		return nil, fmt.Errorf("failed to get public key: %s", err)
	}
	m.jwkPublicKey = publicKey

	return m, nil
}

func (m *AuthenticationModule[TAccessTokenCustomClaims, TRefreshTokenCustomClaims]) VerifyAccessToken(ctx context.Context, accessToken string) (*AuthenticationJWTClaims[TAccessTokenCustomClaims], error) {
	var claims AuthenticationJWTClaims[TAccessTokenCustomClaims]
	var err error

	verifiedToken, err := jwt.Parse([]byte(accessToken), jwt.WithKey(jwa.RS256(), m.jwkPublicKey))
	if err != nil {
		fmt.Printf("failed to verify access token: %s\n", err)
		return nil, err
	}

	tokenBytes, err := json.Marshal(verifiedToken)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal access token: %s", err)
	}

	err = json.Unmarshal(tokenBytes, &claims)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal access token claims: %s", err)
	}

	return &claims, nil
}

func (m *AuthenticationModule[TAccessTokenCustomClaims, TRefreshTokenCustomClaims]) VerifyRefreshToken(ctx context.Context, refreshToken string) (*AuthenticationJWTClaims[TRefreshTokenCustomClaims], error) {
	var claims AuthenticationJWTClaims[TRefreshTokenCustomClaims]
	var err error

	verifiedToken, err := jwt.Parse([]byte(refreshToken),
		jwt.WithKey(jwa.RS256(), m.jwkPublicKey))
	if err != nil {
		fmt.Printf("failed to verify refresh token: %s\n", err)
		return nil, err
	}

	tokenBytes, err := json.Marshal(verifiedToken)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal refresh token: %s", err)
	}

	err = json.Unmarshal(tokenBytes, &claims)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal refresh token claims: %s", err)
	}

	return &claims, nil
}

func (m *AuthenticationModule[TAccessTokenCustomClaims, TRefreshTokenCustomClaims]) GenerateToken(ctx context.Context, subject string, accessTokenCustomClaims TAccessTokenCustomClaims, refreshTokenCustomClaims TRefreshTokenCustomClaims) (string, string, error) {
	accessToken, refreshToken, err := m.buildToken(subject, "", accessTokenCustomClaims, refreshTokenCustomClaims)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (m *AuthenticationModule[TAccessTokenCustomClaims, TRefreshTokenCustomClaims]) GenerateTokenWithScopes(ctx context.Context, subject string, scopes string, accessTokenCustomClaims TAccessTokenCustomClaims, refreshTokenCustomClaims TRefreshTokenCustomClaims) (string, string, error) {
	accessToken, refreshToken, err := m.buildToken(subject, scopes, accessTokenCustomClaims, refreshTokenCustomClaims)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (m *AuthenticationModule[TAccessTokenCustomClaims, TRefreshTokenCustomClaims]) RefreshToken(ctx context.Context, subject string, refreshToken string, newAccessTokenCustomClaims TAccessTokenCustomClaims, newRefreshTokenCustomClaims TRefreshTokenCustomClaims) (string, string, error) {
	refreshTokenClaims, err := m.VerifyRefreshToken(ctx, refreshToken)
	if err != nil {
		return "", "", fmt.Errorf("invalid refresh token: %w", err)
	}

	if refreshTokenClaims.Subject != subject {
		return "", "", fmt.Errorf("refresh token subject does not match target subject")
	}

	existingScope := refreshTokenClaims.Scope

	newAccessToken, newRefreshToken, err := m.GenerateTokenWithScopes(ctx, subject, existingScope, newAccessTokenCustomClaims, newRefreshTokenCustomClaims)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate new tokens: %w", err)
	}

	return newAccessToken, newRefreshToken, nil
}

func (m *AuthenticationModule[TAccessTokenCustomClaims, TRefreshTokenCustomClaims]) buildToken(subject string, scopes string, accessTokenCustomClaims TAccessTokenCustomClaims, refreshTokenCustomClaims TRefreshTokenCustomClaims) (string, string, error) {
	accessToken, err := m.buildAccessToken(subject, scopes, accessTokenCustomClaims)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := m.buildRefreshToken(subject, refreshTokenCustomClaims)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (m *AuthenticationModule[TAccessTokenCustomClaims, TRefreshTokenCustomClaims]) buildAccessToken(subject string, scopes string, customClaims TAccessTokenCustomClaims) (string, error) {
	builder := jwt.NewBuilder().
		Subject(subject).
		IssuedAt(time.Now()).
		Expiration(time.Now().Add(time.Duration(m.accessTokenExpirationMinutes)*time.Minute)).
		NotBefore(time.Now()).
		Claim("scope", scopes)

	claimsJson, err := json.Marshal(customClaims)
	if err != nil {
		return "", fmt.Errorf("failed to marshal access token claims: %s", err)
	}

	var claimsMap map[string]any
	err = json.Unmarshal(claimsJson, &claimsMap)
	if err != nil {
		return "", fmt.Errorf("failed to unmarshal access token claims: %s", err)
	}

	builder.Claim("custom", claimsMap)

	token, err := builder.Build()
	if err != nil {
		return "", fmt.Errorf("failed to build access token: %s", err)
	}

	signed, err := jwt.Sign(token, jwt.WithKey(jwa.RS256(), m.jwkPrivateKey))
	if err != nil {
		fmt.Printf("failed to sign access token: %s\n", err)
		return "", err
	}

	return string(signed), nil
}

func (m *AuthenticationModule[TAccessTokenCustomClaims, TRefreshTokenCustomClaims]) buildRefreshToken(subject string, customClaims TRefreshTokenCustomClaims) (string, error) {
	builder := jwt.NewBuilder().
		Subject(subject).
		IssuedAt(time.Now()).
		Expiration(time.Now().Add(time.Duration(m.refreshTokenExpirationMinutes) * time.Minute)).
		NotBefore(time.Now())

	claimsJson, err := json.Marshal(customClaims)
	if err != nil {
		return "", fmt.Errorf("failed to marshal refresh token claims: %s", err)
	}

	var claimsMap map[string]any
	err = json.Unmarshal(claimsJson, &claimsMap)
	if err != nil {
		return "", fmt.Errorf("failed to unmarshal refresh token claims: %s", err)
	}

	for k, v := range claimsMap {
		builder.Claim(k, v)
	}

	token, err := builder.Build()
	if err != nil {
		return "", fmt.Errorf("failed to build refresh token: %s", err)
	}

	signed, err := jwt.Sign(token, jwt.WithKey(jwa.RS256(), m.jwkPrivateKey))
	if err != nil {
		return "", fmt.Errorf("failed to sign refresh token: %s", err)
	}

	return string(signed), nil
}
