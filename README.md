# Progress Academy

Plataforma de treinamentos e mentorias em tecnologia. Ver especificação
completa em [specs/project-spec.md](specs/project-spec.md) e
[specs/design-system.md](specs/design-system.md).

## Stack

Go + Fiber, `html/template` (SSR) + HTMX, MySQL, Mercado Pago. Sem
frontend separado — toda a renderização é server-side.

## Requisitos

- Go 1.23+
- MySQL 8+

## Setup local

1. Copie `.env.example` para `.env` e ajuste as credenciais do MySQL.
2. Crie o banco (`CREATE DATABASE progress_academy;`).
3. Rode as migrations:

   ```
   go run ./cmd/migrate up
   ```

4. Suba o servidor:

   ```
   go run ./cmd/server
   ```

   A aplicação sobe em `http://localhost:3000` (porta configurável via
   `APP_PORT`). Health check em `/health`.

Se preferir, os mesmos comandos estão disponíveis via `make dev`,
`make migrate-up`, `make migrate-down`, `make build` (requer `make`
instalado).

## Migrations

Os arquivos ficam em `migrations/`, no formato do
[golang-migrate](https://github.com/golang-migrate/migrate)
(`NNNNNN_nome.up.sql` / `.down.sql`). Para criar uma nova migration,
adicione o próximo par de arquivos numerado manualmente (não há
dependência do CLI do golang-migrate — o runner em `cmd/migrate` usa a
biblioteca diretamente).

`enrollments.payment_id` e `payments.enrollment_id` se referenciam
mutuamente; por isso a tabela `enrollments` é criada primeiro sem a FK
para `payments`, e a constraint é adicionada em
`000008_add_payment_fk_to_enrollments` depois que `payments` existe.

## Estrutura

```
cmd/
  server/     entrypoint HTTP
  migrate/    runner de migrations
internal/
  config/     carregamento de config por ambiente (.env)
  database/   conexão MySQL via sqlx
  server/     app Fiber, middlewares, rotas
  handlers/   handlers HTTP
migrations/   migrations SQL (golang-migrate)
web/
  templates/  views html/template
  static/     css/js/imagens
```

## Estado atual

Este é o setup inicial (Fase 0 do roadmap): estrutura do projeto,
conexão com o banco, migrations e uma home de exemplo aplicando os
tokens do design system. Os módulos de autenticação, checkout, LMS e
admin descritos em `specs/project-spec.md` ainda não foram
implementados.
