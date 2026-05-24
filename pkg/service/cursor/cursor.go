package cursor

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"
)

// CursorInfo represents the cursor information for pagination
type CursorInfo struct {
	ID        string    `json:"id"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Encode encodes cursor information to base64 string
func Encode(id string, updatedAt time.Time) (string, error) {
	cursorInfo := CursorInfo{
		ID:        id,
		UpdatedAt: updatedAt,
	}

	jsonBytes, err := json.Marshal(cursorInfo)
	if err != nil {
		return "", fmt.Errorf("failed to marshal cursor JSON: %w", err)
	}

	return base64.StdEncoding.EncodeToString(jsonBytes), nil
}

// Decode decodes base64 cursor string to cursor information
func Decode(encodedCursor string) (*CursorInfo, error) {
	if encodedCursor == "" {
		return nil, fmt.Errorf("empty cursor")
	}

	jsonBytes, err := base64.StdEncoding.DecodeString(encodedCursor)
	if err != nil {
		return nil, fmt.Errorf("failed to decode base64 cursor: %w", err)
	}

	var cursor CursorInfo
	err = json.Unmarshal(jsonBytes, &cursor)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal cursor JSON: %w", err)
	}

	return &cursor, nil
}
