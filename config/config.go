package config

type Config interface {
	HttpAddress() string
	DbURI() string
	MigrationsDIR() string
	RosterAddress() string
	KafkaBrokers() []string
}
