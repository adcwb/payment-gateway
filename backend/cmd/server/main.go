package main

import (
	"flag"
	"os"

	"github.com/go-kratos/kratos/v2/log"
	"gopkg.in/yaml.v3"

	"github.com/adcwb/payment-gateway/internal/conf"
)

var flagconf string

func init() {
	flag.StringVar(&flagconf, "conf", "configs/config.yaml", "config path, e.g. -conf configs/config.yaml")
}

func main() {
	flag.Parse()

	logger := log.With(log.NewStdLogger(os.Stdout),
		"ts", log.DefaultTimestamp,
		"caller", log.DefaultCaller,
		"service", "payment-gateway",
	)
	helper := log.NewHelper(logger)

	raw, err := os.ReadFile(flagconf)
	if err != nil {
		helper.Fatalf("read config %q: %v", flagconf, err)
	}
	var bc conf.Bootstrap
	if err := yaml.Unmarshal(raw, &bc); err != nil {
		helper.Fatalf("parse config: %v", err)
	}
	bc.ApplyEnvOverrides()

	if bc.System.AdminToken == "" {
		helper.Warn("PAYGW_ADMIN_TOKEN / system.admin_token is empty — the management plane is OPEN. Never expose an unconfigured instance to an untrusted network.")
	}
	if len(bc.System.EncryptionKey) != 32 {
		helper.Fatalf("system.encryption_key must be exactly 32 bytes, got %d", len(bc.System.EncryptionKey))
	}

	app, cleanup, err := wireApp(&bc, logger)
	if err != nil {
		helper.Fatalf("wire app: %v", err)
	}
	defer cleanup()

	if err := app.Run(); err != nil {
		helper.Fatalf("app run: %v", err)
	}
}
