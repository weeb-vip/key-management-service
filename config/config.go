package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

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

// DBConfig is the Postgres connection.
//
// It is read from the same DatabaseConfig__* variables the .NET service this
// replaces reads (ASP.NET maps "__" to a configuration section), so the
// existing deployment's configmap works unchanged. It is deliberately NOT
// read from DBHOST/DBNAME/DBUSERNAME/DBPASSWORD: the shared graphql chart
// injects those into every service's configmap, pointing at an unrelated
// database, and this service must never connect there. See LoadDBConfig.
type DBConfig struct {
	Host     string
	Port     uint
	Database string
	User     string
	Password string
	// SSLMode is passed to Postgres as sslmode. The .NET service hardcoded
	// SslMode.Disable, so that is the default.
	SSLMode string
}

const (
	EnvDBHost     = "DatabaseConfig__Host"
	EnvDBPort     = "DatabaseConfig__Port"
	EnvDBDatabase = "DatabaseConfig__Database"
	EnvDBUser     = "DatabaseConfig__User"
	EnvDBPassword = "DatabaseConfig__Password"
	EnvDBSSLMode  = "DatabaseConfig__SslMode"
)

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

// securityRulesPrefix is the environment form of the .NET service's
// Security:Rules section: Security__Rules__<operation>__Header and
// Security__Rules__<operation>__Value.
const securityRulesPrefix = "Security__Rules__"

// LoadConfig reads the configuration from the environment.
func LoadConfig() (Config, error) {
	var config = Config{}
	// No config files are loaded; configor only applies env tags and defaults.
	if err := configor.Load(&config); err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}

	// Both are overwritten wholesale so that nothing configor may have bound
	// (it derives names for untagged fields) can leak into them.
	dbConfig, err := LoadDBConfig(os.LookupEnv)
	if err != nil {
		return Config{}, err
	}
	config.DBConfig = dbConfig

	rules, err := LoadSecurityRules(os.Environ())
	if err != nil {
		return Config{}, err
	}
	config.SecurityConfig = SecurityConfig{Rules: rules}

	return config, nil
}

func LoadConfigOrPanic() Config {
	config, err := LoadConfig()
	if err != nil {
		panic(err)
	}

	return config
}

// LoadDBConfig reads the DatabaseConfig__* variables through lookup. Only
// those names are consulted; any other variable, in particular the inherited
// DBHOST family, is ignored.
func LoadDBConfig(lookup func(string) (string, bool)) (DBConfig, error) {
	get := func(name, fallback string) string {
		if value, ok := lookup(name); ok && value != "" {
			return value
		}

		return fallback
	}

	cfg := DBConfig{
		Host:     get(EnvDBHost, "localhost"),
		Database: get(EnvDBDatabase, "keymanagement"),
		User:     get(EnvDBUser, "postgres"),
		Password: get(EnvDBPassword, ""),
		SSLMode:  get(EnvDBSSLMode, "disable"),
	}

	rawPort := get(EnvDBPort, "5432")
	port, err := strconv.ParseUint(rawPort, 10, 16)
	if err != nil || port == 0 {
		return DBConfig{}, fmt.Errorf("invalid %s %q: must be a port number", EnvDBPort, rawPort)
	}
	cfg.Port = uint(port)

	return cfg, nil
}

// LoadSecurityRules parses Security__Rules__<operation>__Header/Value pairs
// out of environ (KEY=VALUE entries). The Header/Value suffix is matched
// case-insensitively, as ASP.NET configuration keys are; the operation name
// is kept as written because it is matched against the schema's
// @protected(operation:) argument.
//
// A rule with only one half configured is an error rather than being
// ignored, so that a typo fails the deployment instead of silently leaving
// an operation open.
func LoadSecurityRules(environ []string) (map[string]SecurityRule, error) {
	rules := map[string]SecurityRule{}

	for _, entry := range environ {
		name, value, found := strings.Cut(entry, "=")
		if !found || len(name) <= len(securityRulesPrefix) ||
			!strings.EqualFold(name[:len(securityRulesPrefix)], securityRulesPrefix) {
			continue
		}

		rest := name[len(securityRulesPrefix):]
		sep := strings.LastIndex(rest, "__")
		if sep <= 0 {
			return nil, fmt.Errorf("invalid security rule variable %s: expected %s<operation>__Header or __Value", name, securityRulesPrefix)
		}
		operation, field := rest[:sep], rest[sep+2:]

		rule := rules[operation]
		switch strings.ToLower(field) {
		case "header":
			rule.Header = value
		case "value":
			rule.Value = value
		default:
			return nil, fmt.Errorf("invalid security rule variable %s: unknown field %q", name, field)
		}
		rules[operation] = rule
	}

	for operation, rule := range rules {
		if rule.Header == "" || rule.Value == "" {
			return nil, fmt.Errorf("incomplete security rule for operation %q: both %s%s__Header and %s%s__Value must be set and non-empty",
				operation, securityRulesPrefix, operation, securityRulesPrefix, operation)
		}
	}

	return rules, nil
}
