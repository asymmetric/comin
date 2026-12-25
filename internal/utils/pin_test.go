package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCheckPinURL(t *testing.T) {
	for _, url := range []string{
		"https://cache.example.org/pins/main",
		"http://localhost:8080/pins/main",
		"http://127.0.0.1/pins/main",
		"http://[::1]:8080/pins/main",
	} {
		assert.NoError(t, CheckPinURL(url), url)
	}
	for _, url := range []string{
		"",
		"cache.example.org/pins/main",
		"http://cache.example.org/pins/main",
		"http://localhost.example.org/pins/main",
		"http://127.0.0.1@example.org/pins/main",
		"ftp://localhost/pins/main",
		"https:///pins/main",
	} {
		assert.Error(t, CheckPinURL(url), url)
	}
}
