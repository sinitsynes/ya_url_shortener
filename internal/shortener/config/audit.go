package config

const AuditDefaultTimeout = 5

type AuditConfig struct {
	URL     string `env:"AUDIT_URL"`
	File    string `env:"AUDIT_FILE"`
	Timeout int
}
