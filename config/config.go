package config

import (
	"github.com/koer/koer-module/pkg/config"
)

// Config is the service-specific configuration.
// Compose only the infra configs your bounded context actually needs.
type Config struct {
	GRPC       config.GRPCConfig
	MySQL      config.MySQLConfig
	PostgreSQL config.PostgreSQLConfig
	Redis      config.RedisConfig
	Logger     config.LoggerConfig
	Tracing    config.TracingConfig
	GRPCClient config.GRPCClientConfig

	// PublicMethods lists full gRPC method paths that bypass auth.
	// e.g. "/user.v1.UserService/CreateUser"
	PublicMethods []string `env:"PUBLIC_GRPC_METHODS" envSeparator:"," envDefault:""`
}

// init populates the gRPC client service targets this service depends on.
// Addresses are resolved automatically by the GRPCClientManager from the
// centralised ServiceRegistry in koer-module. For production overrides,
// set AUTH_SERVICE_ADDR / USER_SERVICE_ADDR env vars.
func (c *Config) Init() {
	c.GRPCClient.Services = []config.GRPCServiceTarget{
		{Name: "auth-service", Enabled: true},
		{Name: "user-service", Enabled: true},
	}
}
