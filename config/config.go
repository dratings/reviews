package config

type Config interface {
	GrpcAddress() string
	HttpAddress() string
	DbURI() string
	MigrationsDIR() string
	RosterAddress() string
	KafkaBrokers() []string
}
