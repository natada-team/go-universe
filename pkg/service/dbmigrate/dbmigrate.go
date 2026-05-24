package dbmigrate

import (
	"strconv"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/rs/zerolog/log"
)

type Migration interface {
	Up() error
	Down() error
	Steps(n int) error
	Force(version int) error
	Version() (version uint, dirty bool, err error)
	Run()
}

type MigrationModule struct {
	migrationController *migrate.Migrate
	migrationConfig     *MigrationConfig
}

type MigrationOpts struct {
	MigrationConfig *MigrationConfig
}

func NewMigration(opts MigrationOpts) Migration {
	migrationModule := &MigrationModule{
		migrationConfig: opts.MigrationConfig,
	}
	migrationController, err := migrate.New(opts.MigrationConfig.SourceDSN, opts.MigrationConfig.DatabaseDSN)
	if err != nil {
		log.Fatal().Err(err).Msgf("failed to initialize migration for %s", opts.MigrationConfig.Name)
	}
	migrationModule.migrationController = migrationController
	return migrationModule
}

func (m *MigrationModule) Up() error {
	log.Info().Msgf("running migration up for %s", m.migrationConfig.Name)
	err := m.migrationController.Up()
	if err != nil && strings.Contains(err.Error(), "no change") {
		return nil
	}
	return err
}

func (m *MigrationModule) Down() error {
	log.Info().Msgf("running migration down for %s", m.migrationConfig.Name)
	return m.migrationController.Down()
}

func (m *MigrationModule) Steps(n int) error {
	log.Info().Msgf("running migration steps to %d for %s", n, m.migrationConfig.Name)
	return m.migrationController.Steps(n)
}

func (m *MigrationModule) Force(version int) error {
	log.Info().Msgf("running migration force to %d for %s", version, m.migrationConfig.Name)
	return m.migrationController.Force(version)
}

func (m *MigrationModule) Version() (version uint, dirty bool, err error) {
	version, dirty, err = m.migrationController.Version()
	log.Info().Msgf("current migration version for %s is %d, dirty: %t", m.migrationConfig.Name, version, dirty)
	return version, dirty, err
}

func (m *MigrationModule) Run() {
	if len(m.migrationConfig.Commands) == 0 {
		err := m.Up()
		if err != nil {
			log.Fatal().Err(err).Msgf("failed to run db migration up command up for %s", m.migrationConfig.Name)
		}
	}
	for _, command := range m.migrationConfig.Commands {
		commandAndArgs := strings.Split(command, " ")
		if commandAndArgs[0] == "up" {
			err := m.Up()
			if err != nil {
				log.Fatal().Err(err).Msgf("failed to run db migration up command for %s", m.migrationConfig.Name)
			}
		}
		if commandAndArgs[0] == "down" {
			err := m.Down()
			if err != nil {
				log.Fatal().Err(err).Msgf("failed to run db migration down command for %s", m.migrationConfig.Name)
			}
		}
		if commandAndArgs[0] == "steps" {
			n, err := strconv.Atoi(commandAndArgs[1])
			if err != nil {
				log.Fatal().Err(err).Msgf("failed to convert steps to int for %s", m.migrationConfig.Name)
			}
			err = m.Steps(n)
			if err != nil {
				log.Fatal().Err(err).Msgf("failed to run db migration steps command for %s", m.migrationConfig.Name)
			}
		}
		if commandAndArgs[0] == "force" {
			n, err := strconv.Atoi(commandAndArgs[1])
			if err != nil {
				log.Fatal().Err(err).Msgf("failed to convert force version to int for %s", m.migrationConfig.Name)
			}
			err = m.Force(n)
			if err != nil {
				log.Fatal().Err(err).Msgf("failed to run db migration force command for %s", m.migrationConfig.Name)
			}
		}
	}
}
