// Command migrate aplica (ou reverte) as migrations do banco MySQL a
// partir dos arquivos em ./migrations.
//
// Uso:
//
//	go run ./cmd/migrate up
//	go run ./cmd/migrate down
//	go run ./cmd/migrate version
//	go run ./cmd/migrate force <versão>
package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	_ "github.com/go-sql-driver/mysql"

	"progress-academy/internal/config"
)

const migrationsPath = "file://migrations"

func main() {
	if len(os.Args) < 2 {
		log.Fatal("uso: go run ./cmd/migrate [up|down|version|force <versão>]")
	}
	cmd := os.Args[1]

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	db, err := sql.Open("mysql", cfg.DB.DSN())
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer db.Close()

	driver, err := mysql.WithInstance(db, &mysql.Config{})
	if err != nil {
		log.Fatalf("migrate driver: %v", err)
	}

	m, err := migrate.NewWithDatabaseInstance(migrationsPath, "mysql", driver)
	if err != nil {
		log.Fatalf("migrate: %v", err)
	}

	switch cmd {
	case "up":
		err = m.Up()
	case "down":
		err = m.Steps(-1)
	case "version":
		version, dirty, verr := m.Version()
		if verr != nil {
			err = verr
		} else {
			fmt.Printf("versão atual: %d (dirty=%v)\n", version, dirty)
		}
	case "force":
		if len(os.Args) < 3 {
			log.Fatal("uso: go run ./cmd/migrate force <versão>")
		}
		var version int
		if _, serr := fmt.Sscanf(os.Args[2], "%d", &version); serr != nil {
			log.Fatalf("versão inválida: %v", serr)
		}
		err = m.Force(version)
	default:
		log.Fatalf("comando desconhecido: %s", cmd)
	}

	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Fatalf("migrate %s: %v", cmd, err)
	}

	log.Printf("migrate %s: ok", cmd)
}
