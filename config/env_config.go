package config

import (
	"fmt"
	"net"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type EnvConfig struct {
	// GRPC
	GrpcHost string `env:"GRPC_HOST" envDefault:"localhost"`
	GrpcPort string `env:"GRPC_PORT" envDefault:"50052"`
	// HTTP
	HttpHost string `env:"HTTP_HOST,required"`
	HttpPort string `env:"HTTP_PORT,required"`
	// PostgreSQL
	PostgresHost     string `env:"POSTGRES_HOST,required"`
	PostgresPort     string `env:"POSTGRES_PORT,required"`
	PostgresDatabase string `env:"POSTGRES_DATABASE,required"`
	PostgresUser     string `env:"POSTGRES_USER,required"`
	PostgresPassword string `env:"POSTGRES_PASSWORD,required"`
	// MigrationsDir
	MigrationsDir string `env:"MIGRATIONS_DIR" envDefault:"migrations"`
	// Roster
	RosterAddr string `env:"ROSTER_GRPC_ADDRESS,required"`
	// Kafka
	KafkaBrokerList []string `env:"KAFKA_BROKERS,required" envSeparator:","`
}

func NewEnvConfig(file string) (Config, error) {
	err := godotenv.Load(file)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	var cfg EnvConfig
	err = env.Parse(&cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (c *EnvConfig) GrpcAddress() string {
	return net.JoinHostPort(c.GrpcHost, c.GrpcPort)
}

func (c *EnvConfig) HttpAddress() string {
	return net.JoinHostPort(c.HttpHost, c.HttpPort)
}

func (c *EnvConfig) DbURI() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s",
		c.PostgresUser,
		c.PostgresPassword,
		c.PostgresHost,
		c.PostgresPort,
		c.PostgresDatabase,
	)
}

func (c *EnvConfig) MigrationsDIR() string {
	return c.MigrationsDir
}

func (c *EnvConfig) RosterAddress() string {
	return c.RosterAddr
}

func (c *EnvConfig) KafkaBrokers() []string {
	return c.KafkaBrokerList
}
