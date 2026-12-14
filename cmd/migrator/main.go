package main

import (
	"context"
	"database/sql"
	"flag"
	"log"
	"reviews/config"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

const configFile = ".env"

func main() {
	ctx := context.Background()

	command := flag.String("cmd", "", "команда: up, down")
	flag.Parse()

	cfg, err := config.NewEnvConfig(configFile)
	if err != nil {
		log.Fatalf("ошибка при загрузке конфига: %v", err)
	}

	conDB, err := pgx.Connect(ctx, cfg.DbURI())
	if err != nil {
		log.Fatalf("ошибка при подключении к базе данных: %v", err)
		return
	}

	err = conDB.Ping(ctx)
	if err != nil {
		log.Fatalf("база данных недоступна: %v", err)
		return
	}

	migratorRunner := NewMigrator(stdlib.OpenDB(*conDB.Config().Copy()), cfg.MigrationsDIR())

	if *command == "down" {
		err := RunMigrateDown(*migratorRunner)
		if err != nil {
			log.Fatalf("ошибка при запуске down-миграций: %v", err)
		}
	} else if *command == "up" {
		err := RunMigrateUp(*migratorRunner)
		if err != nil {
			log.Fatalf("ошибка при запуске up-миграций: %v", err)
		}
	} else {
		log.Fatal("не распознана флаг команды запуска миграций, возможные значения: up или down")
	}

}

type Migrator struct {
	db            *sql.DB
	migrationsDir string
}

func NewMigrator(db *sql.DB, migrationsDir string) *Migrator {
	return &Migrator{db: db, migrationsDir: migrationsDir}
}

func RunMigrateUp(m Migrator) error {
	err := goose.Up(m.db, m.migrationsDir)
	if err != nil {
		return err
	}

	return nil
}

func RunMigrateDown(m Migrator) error {
	err := goose.Down(m.db, m.migrationsDir)
	if err != nil {
		return err
	}

	return nil
}
