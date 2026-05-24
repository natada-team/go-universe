package authsvc

import (
	"encoding/json"
	"fmt"
	"time"
)

// JWTTimestamp represents a JWT timestamp that can be unmarshaled from Unix timestamp
type JWTTimestamp struct {
	time.Time
}

// UnmarshalJSON implements custom JSON unmarshaling for JWT timestamps
func (jt *JWTTimestamp) UnmarshalJSON(data []byte) error {
	// Try to unmarshal as Unix timestamp (number)
	var timestamp int64
	if err := json.Unmarshal(data, &timestamp); err == nil {
		jt.Time = time.Unix(timestamp, 0)
		return nil
	}

	// Fallback: try to unmarshal as RFC3339 string
	var timeStr string
	if err := json.Unmarshal(data, &timeStr); err == nil {
		parsedTime, err := time.Parse(time.RFC3339, timeStr)
		if err != nil {
			return fmt.Errorf("failed to parse time string: %w", err)
		}
		jt.Time = parsedTime
		return nil
	}

	return fmt.Errorf("unable to unmarshal JWT timestamp from: %s", string(data))
}

// MarshalJSON implements custom JSON marshaling for JWT timestamps
func (jt JWTTimestamp) MarshalJSON() ([]byte, error) {
	return json.Marshal(jt.Unix())
}

type AuthenticationJWTClaims[T any] struct {
	Subject    string       `json:"sub"` // User ID
	IssuedAt   JWTTimestamp `json:"iat"`
	NotBefore  JWTTimestamp `json:"nbf"`
	JWTID      string       `json:"jti"`
	Issuer     string       `json:"iss"`
	Expiration JWTTimestamp `json:"exp"`
	Audience   []string     `json:"aud"`
	Scope      string       `json:"scope"`

	Custom T `json:"custom"`
}
