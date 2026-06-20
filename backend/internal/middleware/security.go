package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

var htmlTagRegex = regexp.MustCompile(`<[^>]*>`)

// SecurityHeaders sets important security headers on every response.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Next()
	}
}

// InputSanitize trims whitespace and strips HTML tags from all JSON string
// fields in the request body. Non-JSON requests pass through unmodified.
func InputSanitize() gin.HandlerFunc {
	return func(c *gin.Context) {
		contentType := c.GetHeader("Content-Type")
		if !strings.Contains(contentType, "application/json") {
			c.Next()
			return
		}

		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.Next()
			return
		}
		c.Request.Body.Close()

		sanitized, err := sanitizeJSONBody(body)
		if err != nil {
			// On parse failure leave the original body intact so downstream
			// handlers can report the error themselves.
			c.Request.Body = io.NopCloser(bytes.NewReader(body))
			c.Next()
			return
		}

		c.Request.Body = io.NopCloser(bytes.NewReader(sanitized))
		c.Next()
	}
}

// sanitizeJSONBody walks a raw JSON payload, trims and strips HTML from every string value.
func sanitizeJSONBody(raw []byte) ([]byte, error) {
	var data interface{}
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}

	cleaned := sanitizeValue(data)
	return json.Marshal(cleaned)
}

func sanitizeValue(v interface{}) interface{} {
	switch val := v.(type) {
	case map[string]interface{}:
		out := make(map[string]interface{}, len(val))
		for k, vv := range val {
			out[k] = sanitizeValue(vv)
		}
		return out
	case []interface{}:
		out := make([]interface{}, len(val))
		for i, vv := range val {
			out[i] = sanitizeValue(vv)
		}
		return out
	case string:
		s := strings.TrimSpace(val)
		s = htmlTagRegex.ReplaceAllString(s, "")
		return s
	default:
		return v
	}
}
