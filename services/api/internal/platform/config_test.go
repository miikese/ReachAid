package platform

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestLiveConfigFailsClosed(t *testing.T) {
	valid := Config{Env: "production", Origin: "https://reachaid.example", RateSecret: strings.Repeat("r", 40), FreshnessDays: 90, MailProvider: "capture", MFAKey: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("m", 32)))}
	if e := valid.Validate(); e != nil {
		t.Fatal(e)
	}
	for _, change := range []func(*Config){func(c *Config) { c.Demo = true }, func(c *Config) { c.Env = "prod" }, func(c *Config) { c.Origin = "http://reachaid.example" }, func(c *Config) { c.Origin += "/path" }, func(c *Config) { c.Origin += "?token=private" }, func(c *Config) { c.MFAKey = "short" }, func(c *Config) { c.RegistrationOpen = true }, func(c *Config) { c.RateSecret = "REPLACE_WITH_AT_LEAST_32_RANDOM_CHARACTERS" }, func(c *Config) { c.FreshnessDays = 999 }} {
		c := valid
		change(&c)
		if c.Validate() == nil {
			t.Fatalf("unsafe config accepted %+v", c)
		}
	}
	valid.Env = "staging"
	valid.Demo = true
	if valid.Validate() == nil {
		t.Fatal("staging accepted demo fixtures")
	}
}
