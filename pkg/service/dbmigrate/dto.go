package dbmigrate

type MigrationConfig struct {
	Name        string
	DatabaseDSN string
	SourceDSN   string
	Commands    []string
}
