package config

import (
	"fmt"
	"net/url"
	"strings"
)

type ServerConfig struct {
	ListenAddress string `yaml:"listen_address" mapstructure:"listen_address"`
	PublicURL     string `yaml:"public_url" mapstructure:"public_url"`
	Issuer        string `yaml:"issuer" mapstructure:"issuer"`
	Audience      string `yaml:"audience" mapstructure:"audience"`
}

func (c *ServerConfig) ResourceURL() string {
	return c.PublicURL + "/mcp"
}

func (c *ServerConfig) ResourceMetadataURL() string {
	return c.PublicURL + "/.well-known/oauth-protected-resource"
}

func (c *ServerConfig) normalize() error {
	c.PublicURL = strings.TrimRight(c.PublicURL, "/")

	if c.ListenAddress == "" {
		return fmt.Errorf("listen_address is required")
	}
	if c.Issuer == "" {
		return fmt.Errorf("issuer is required")
	}
	if c.PublicURL == "" {
		return fmt.Errorf("public_url is required")
	}
	u, err := url.Parse(c.PublicURL)
	if err != nil {
		return fmt.Errorf("public_url %q is not a valid URL : %w", c.PublicURL, err)
	}
	if u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("public_url %q must include a scheme and host", c.PublicURL)
	}
	if u.Path != "" {
		return fmt.Errorf("public_url %q must not include a path", c.PublicURL)
	}

	if c.Audience == "" {
		c.Audience = c.ResourceURL()
	}
	return nil
}
