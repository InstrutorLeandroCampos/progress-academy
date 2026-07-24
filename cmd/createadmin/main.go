// Command createadmin cria (ou promove) um usuário com papel "admin".
// Não há cadastro público de admin — este é o único jeito de criar o
// primeiro acesso ao painel administrativo.
//
// Uso:
//
//	go run ./cmd/createadmin -name "Nome" -email admin@progress.academy -password "senha-forte"
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"log"

	"progress-academy/internal/auth"
	"progress-academy/internal/config"
	"progress-academy/internal/database"
	"progress-academy/internal/models"
	"progress-academy/internal/store"
)

func main() {
	name := flag.String("name", "", "nome do admin")
	email := flag.String("email", "", "e-mail de login")
	password := flag.String("password", "", "senha (mín. 8 caracteres)")
	flag.Parse()

	if *name == "" || *email == "" || len(*password) < 8 {
		log.Fatal("uso: go run ./cmd/createadmin -name \"Nome\" -email admin@progress.academy -password \"senha-forte\" (mín. 8 caracteres)")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	db, err := database.Connect(cfg.DB)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	ctx := context.Background()

	if _, err := store.UserByEmail(ctx, db, *email); err == nil {
		log.Fatalf("já existe um usuário com o e-mail %s", *email)
	} else if !errors.Is(err, store.ErrNotFound) && !errors.Is(err, sql.ErrNoRows) {
		log.Fatalf("verificar usuário existente: %v", err)
	}

	hash, err := auth.HashPassword(*password)
	if err != nil {
		log.Fatalf("hash da senha: %v", err)
	}

	id, err := store.CreateUser(ctx, db, *name, *email, hash, models.RoleAdmin)
	if err != nil {
		log.Fatalf("criar admin: %v", err)
	}

	log.Printf("admin criado com sucesso (id=%d, email=%s)", id, *email)
}
