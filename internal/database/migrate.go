package database

import (
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
)

type Migrator struct {
	m *migrate.Migrate
}

//todo: старый формат ошибок

func NewMigrator(username, password, host, port, databaseName string) (*Migrator, error) {
	m, err := migrate.New("file://internal/database/migrations",
		fmt.Sprintf("pgx5://postgres:%s:%s@%s:%s/%s", username, password, host, port, databaseName))
	if err != nil {
		return nil, fmt.Errorf("internal/database/migrate.go - NewMigrate, error: %w", err)
	}
	return &Migrator{m}, nil
}

func (m *Migrator) Up() error {
	if err := m.m.Up(); err != nil {
		return fmt.Errorf("internal/database/migrate.go - Up, error: %w", err)
	} else if errors.Is(err, migrate.ErrNoChange) {
		return errors.New("no migrations found")
	}
	return nil
}

func (m *Migrator) Down() error {
	if err := m.m.Down(); err != nil {
		return fmt.Errorf("down migrations: %w", err)
	} else if errors.Is(err, migrate.ErrNoChange) {
		return errors.New("no migrations found")
	}
	return nil
}

func (m *Migrator) Close() error {
	source, database := m.m.Close()
	if source != nil {
		return fmt.Errorf("close migrations source: %w", source)
	}
	if database != nil {
		return fmt.Errorf("close migrations database: %w", database)
	}
	return nil
}

func (m *Migrator) Drop() error {
	if err := m.m.Drop(); err != nil {
		return fmt.Errorf("drop migrations: %w", err)
	} else if errors.Is(err, migrate.ErrNoChange) {
		return errors.New("no migrations found")
	}
	return nil
}
func (m *Migrator) Force(version int) error {
	if err := m.m.Force(version); err != nil {
		return fmt.Errorf("force migrations, version:%d, error:%w", version, err)
	} else if errors.Is(err, migrate.ErrNoChange) {
		return errors.New("no migrations found")
	}
	return nil
}
