package jwt

import (
	"encoding/base64"
	"encoding/json"
	"strings"
)

func Decode(tokenString string) map[string]interface{} {
	parts := strings.Split(tokenString, ".")
	if len(parts) < 2 {
		return map[string]interface{}{"error": "invalid_token_format"}
	}

	payloadPart := parts[1]

	// JWT Base64 genellikle padding'siz olur, onu tamamlayalım
	if m := len(payloadPart) % 4; m != 0 {
		payloadPart += strings.Repeat("=", 4-m)
	}

	// Base64 decode
	payloadBytes, err := base64.URLEncoding.DecodeString(payloadPart)
	if err != nil {
		return map[string]interface{}{"error": "base64_decode_failed"}
	}

	// JSON decode
	var payload map[string]interface{}
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return map[string]interface{}{"error": "json_unmarshal_failed"}
	}

	return payload
}

func GetNested(m map[string]interface{}, keys ...string) interface{} {
	current := interface{}(m)
	for _, k := range keys {
		if mm, ok := current.(map[string]interface{}); ok {
			current = mm[k]
		} else {
			return nil
		}
	}
	return current
}
