package config

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/jinzhu/configor"
)

type Config struct {
	AppConfig      AppConfig `env:"APP_CONFIG"`
	DBConfig       DBConfig
	SecurityConfig SecurityConfig
	KeyConfig      KeyConfig
}

// KeyConfig controls which keys the public keys query serves.
type KeyConfig struct {
	// RetentionHours is how far back, by creation time, the keys query looks.
	// Consumers only need keys that can still verify an unexpired token, so
	// this must exceed the longest token TTL plus the longest time a signer
	// keeps using one key. The default of 168 (7 days) leaves a wide margin
	// over a 15 minute token signed with an hourly-rotated key, and also
	// covers a signer that cannot rotate because registration is failing (it
	// keeps signing with its last key). Zero or negative disables the filter
	// and serves every key.
	RetentionHours int `env:"KEY_RETENTION_HOURS" default:"168"`
}

type AppConfig struct {
	APPName string `default:"key-management-service"`
	Port    int    `env:"PORT" default:"3000"`
	Version string `default:"x.x.x" env:"VERSION"`
	Env     string `default:"development" env:"ENV"`
}

type DBConfig struct {
	Host               string `default:"localhost" env:"DBHOST"`
	DataBase           string `default:"weeb" env:"DBNAME"`
	User               string `default:"weeb" env:"DBUSERNAME"`
	Password           string `required:"true" env:"DBPASSWORD" default:"mysecretpassword"`
	Port               uint   `default:"3306" env:"DBPORT"`
	SSLMode            string `default:"false" env:"DBSSL"`
	MigrationTableName string `env:"DBMIGRATIONTABLE" default:"__migrations_key-management-service"`
}

// SecurityConfig holds the per-operation header rules that guard protected
// fields. An operation without a rule is left unguarded.
type SecurityConfig struct {
	Rules map[string]SecurityRule
}

// SecurityRule requires an incoming request to carry Header with exactly Value.
type SecurityRule struct {
	Header string
	Value  string
}

// securityRulesEnv holds the rules as JSON, e.g.
// {"keys":{"header":"x-api-key","value":"secret"}}
const securityRulesEnv = "SECURITY_RULES"

func LoadConfigOrPanic() Config {
	var config = Config{}
	// Try to load config file, but don't fail if it doesn't exist
	// All important config should come from environment variables anyway
	configor.Load(&config)

	// configor cannot bind a map from the environment, so the security rules
	// are parsed separately.
	rules, err := loadSecurityRules()
	if err != nil {
		panic(err)
	}
	if rules != nil {
		config.SecurityConfig.Rules = rules
	}

	return config
}

func loadSecurityRules() (map[string]SecurityRule, error) {
	raw := os.Getenv(securityRulesEnv)
	if raw == "" {
		return nil, nil
	}

	var rules map[string]SecurityRule
	if err := json.Unmarshal([]byte(raw), &rules); err != nil {
		return nil, fmt.Errorf("invalid %s: %w", securityRulesEnv, err)
	}

	return rules, nil
}
