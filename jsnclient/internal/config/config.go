package config

import (
	"fmt"

	"gopkg.in/ini.v1"
)

// Config represents the main configuration, mirroring the structure of nsclient.ini.
type Config struct {
	Default   DefaultSection
	WebServer WebServerSection
	Scripts   map[string]string
}

// DefaultSection maps to the [/settings/default] section of the INI file.
type DefaultSection struct {
	Password     string   `ini:"password"`
	AllowedHosts []string `ini:"allowed hosts,,"` // The ",," suffix splits the value by comma.
}

// WebServerSection maps to the [/settings/WEB/server] section.
type WebServerSection struct {
	Port            int    `ini:"port"`
	UseSSL          bool   `ini:"use ssl"`
	Certificate     string `ini:"certificate"`
	CertificateKey  string `ini:"certificate-key"`
}

// LoadConfig loads and parses the configuration from the specified INI file path.
func LoadConfig(path string) (*Config, error) {
	// The INI library requires section names to not contain slashes.
	// We can tell it to use a different separator. Here, we use a dot.
	// But the default nsclient.ini uses slashes in section names.
	// A better approach is to load the file and manually get the sections.
	// The gopkg.in/ini.v1 library supports slashes in section names by default.

	cfg, err := ini.Load(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	config := &Config{}

	// Map the default section
	err = cfg.Section("settings/default").MapTo(&config.Default)
	if err != nil {
		return nil, fmt.Errorf("failed to map [settings/default] section: %w", err)
	}

	// Map the web server section
	err = cfg.Section("settings/WEB/server").MapTo(&config.WebServer)
	if err != nil {
		return nil, fmt.Errorf("failed to map [settings/WEB/server] section: %w", err)
	}
	fmt.Printf("DEBUG: Port read from INI: %s\n", cfg.Section("settings/WEB/server").Key("port").String())

	// Map the scripts section manually
	config.Scripts = make(map[string]string)
	scriptSection, err := cfg.GetSection("settings/external scripts/scripts")
	if err == nil { // Section exists
		config.Scripts = scriptSection.KeysHash()
	}

	return config, nil
}
