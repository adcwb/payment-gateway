package conf

import (
	"os"
	"strconv"
)

// Bootstrap is the top-level configuration, loaded from configs/config.yaml
// and then overridden by PAYGW_* environment variables (ApplyEnvOverrides).
type Bootstrap struct {
	Server   Server   `yaml:"server"`
	Database Database `yaml:"database"`
	Redis    Redis    `yaml:"redis"`
	System   System   `yaml:"system"`
}

type Server struct {
	HTTP   HTTPServer    `yaml:"http"`
	GRPC   GRPCServer    `yaml:"grpc"`
	Metrics MetricsServer `yaml:"metrics"`
}

type HTTPServer struct {
	Addr string `yaml:"addr"`
}

type GRPCServer struct {
	Addr string `yaml:"addr"`
}

type MetricsServer struct {
	Addr string `yaml:"addr"`
}

type Database struct {
	Driver string `yaml:"driver"` // mysql | postgres | sqlite
	DSN    string `yaml:"dsn"`
}

type Redis struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type System struct {
	// AdminToken is the bootstrap platform-admin credential. Empty means the
	// management plane is open — a startup warning is logged in that case.
	AdminToken string `yaml:"admin_token"`
	// EncryptionKey must be exactly 32 bytes; encrypts channel credentials at rest.
	EncryptionKey string `yaml:"encryption_key"`
	// ApplePayDomainAssociationFile is a local path to the file Apple issues
	// per verified domain, served verbatim at
	// /.well-known/apple-developer-merchantid-domain-association
	// (docs/design/06-wallet-tokens-apple-google-pay.md). Empty = 404.
	ApplePayDomainAssociationFile string `yaml:"apple_pay_domain_association_file"`
}

// ApplyEnvOverrides mirrors ai-gateway's conf.ApplyEnvOverrides: every key is
// independently overridable via a PAYGW_* environment variable so deployments
// never have to bake secrets into configs/config.yaml.
func (b *Bootstrap) ApplyEnvOverrides() {
	if v := os.Getenv("PAYGW_HTTP_ADDR"); v != "" {
		b.Server.HTTP.Addr = v
	}
	if v := os.Getenv("PAYGW_GRPC_ADDR"); v != "" {
		b.Server.GRPC.Addr = v
	}
	if v := os.Getenv("PAYGW_METRICS_ADDR"); v != "" {
		b.Server.Metrics.Addr = v
	}
	if v := os.Getenv("PAYGW_DB_DRIVER"); v != "" {
		b.Database.Driver = v
	}
	if v := os.Getenv("PAYGW_DB_DSN"); v != "" {
		b.Database.DSN = v
	}
	if v := os.Getenv("PAYGW_REDIS_ADDR"); v != "" {
		b.Redis.Addr = v
	}
	if v := os.Getenv("PAYGW_REDIS_PASSWORD"); v != "" {
		b.Redis.Password = v
	}
	if v := os.Getenv("PAYGW_REDIS_DB"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			b.Redis.DB = n
		}
	}
	if v := os.Getenv("PAYGW_ADMIN_TOKEN"); v != "" {
		b.System.AdminToken = v
	}
	if v := os.Getenv("PAYGW_ENCRYPTION_KEY"); v != "" {
		b.System.EncryptionKey = v
	}
	if v := os.Getenv("PAYGW_APPLE_PAY_DOMAIN_ASSOCIATION_FILE"); v != "" {
		b.System.ApplePayDomainAssociationFile = v
	}
}
