package util

import (
	"net"
	"net/url"
	"strings"
)

const defaultGalaxyUpstreamURL = "https://galaxy.ansible.com"

// GalaxyUpstreamURL is the Galaxy server behind the built-in one.
func (conf *ConfigType) GalaxyUpstreamURL() string {
	if conf.Galaxy == nil || conf.Galaxy.UpstreamURL == "" {
		return defaultGalaxyUpstreamURL
	}
	return conf.Galaxy.UpstreamURL
}

// GalaxyServerURL is the address of the built-in Galaxy server for a task this process runs. A runner
// always has web_host, the server may not have it and then the task connects to the local port.
func (conf *ConfigType) GalaxyServerURL() string {
	base := conf.WebHost
	if base == "" {
		host := conf.Interface
		if ip := net.ParseIP(strings.Trim(host, "[]")); host == "" || ip != nil && ip.IsUnspecified() {
			host = "127.0.0.1"
		}
		scheme := "http"
		if conf.TLS != nil && conf.TLS.Enabled {
			scheme = "https"
		}
		_, port, err := net.SplitHostPort(conf.Port.Addr())
		if err != nil {
			port = "3000"
		}
		base = (&url.URL{Scheme: scheme, Host: net.JoinHostPort(strings.Trim(host, "[]"), port)}).String()
	}
	return strings.TrimSuffix(base, "/") + "/api/galaxy/"
}

// GalaxyServerCACertFile is the certificate a runner checks its server with, or "".
func (conf *ConfigType) GalaxyServerCACertFile() string {
	if conf.Runner == nil || conf.Runner.Connection == nil {
		return ""
	}
	return conf.Runner.Connection.ServerCACertFile
}
