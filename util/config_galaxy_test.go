package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGalaxyServerURL(t *testing.T) {
	tests := []struct {
		name     string
		conf     ConfigType
		expected string
	}{
		{"web_host", ConfigType{WebHost: "https://ci.example.com/semaphore/"}, "https://ci.example.com/semaphore/api/galaxy/"},
		{"defaults", ConfigType{}, "http://127.0.0.1:3000/api/galaxy/"},
		{"port and all interfaces", ConfigType{Port: ":8080", Interface: "0.0.0.0"}, "http://127.0.0.1:8080/api/galaxy/"},
		{"interface and tls", ConfigType{Interface: "10.0.0.5", TLS: &TLSConfig{Enabled: true}}, "https://10.0.0.5:3000/api/galaxy/"},
		{"ipv6", ConfigType{Interface: "[::1]"}, "http://[::1]:3000/api/galaxy/"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.conf.GalaxyServerURL())
		})
	}
}

func TestValidateConfig_GalaxyUpstreamURL(t *testing.T) {
	tests := map[string]bool{
		"http://hub.example.com":  true,
		"https://hub.example.com": true,
		"ftp://hub.example.com":   false,
	}
	for upstreamURL, valid := range tests {
		t.Run(upstreamURL, func(t *testing.T) {
			assert.Equal(t, valid, validate(&GalaxyConfig{UpstreamURL: upstreamURL, CacheMaxBytes: 1}) == nil)
		})
	}
}

func TestValidateConfig_GalaxyCacheMaxBytes(t *testing.T) {
	for maxBytes, valid := range map[int64]bool{1: true, 5 << 30: true, 0: false, -1: false} {
		err := validate(&GalaxyConfig{UpstreamURL: "https://hub.example.com", CacheMaxBytes: maxBytes})
		assert.Equal(t, valid, err == nil, "%d", maxBytes)
	}
}
