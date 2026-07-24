# Progress Academy

Plataforma de treinamentos e mentorias em tecnologia. Ver especificação
completa em [specs/project-spec.md](specs/project-spec.md) e
[specs/design-system.md](specs/design-system.md).

## Stack

Go + Fiber, `html/template` (SSR) + HTMX, MySQL (via sqlx), Mercado
Pago. Sem frontend separado — toda a renderização é server-side.

## Requisitos

- Go 1.23+
- MySQL 8+

## Setup local

1. Copie `.env.example` para `.env` e ajuste as credenciais do MySQL.
2. Crie o banco (`CREATE DATABASE progress_academy CHARACTER SET utf8mb4;`).
3. Rode as migrations:

   ```
   go run ./cmd/migrate up
   ```

   Isso já popula a tabela `courses` com os 5 cursos do catálogo
   (preços e descrições são placeholder — ver
   `migrations/000010_seed_courses.up.sql`).

4. Crie o primeiro usuário admin (não há cadastro público de admin):

   ```
   go run ./cmd/createadmin -name "Seu nome" -email admin@progress.academy -password "senha-forte"
   ```

5. Suba o servidor:

   ```
   go run ./cmd/server
   ```

   A aplicação sobe em `http://localhost:3000` (porta configurável via
   `APP_PORT`). Health check em `/health`.

Se preferir, os mesmos comandos estão disponíveis via `make dev`,
`make migrate-up`, `make migrate-down`, `make build` (requer `make`
instalado).

## Rotas

| Rota | Método | Descrição |
|---|---|---|
| `/` | GET | Home institucional |
| `/cursos` | GET | Listagem de cursos |
| `/cursos/:slug` | GET | Detalhes do curso |
| `/metodologia` | GET | Página de metodologia |
| `/leads` | POST | Captura de lead (form home/curso, via HTMX) |
| `/login` | GET/POST | Login (e-mail + senha) |
| `/logout` | POST | Encerra a sessão |
| `/admin/leads` | GET | Painel de leads — requer papel `admin` |

## Autenticação

Login por e-mail + senha (hash bcrypt) com sessão via cookie
(`internal/auth`, `internal/server/middleware.go`). Por enquanto só o
papel `admin` tem uma área protegida (`/admin/leads`); cadastro/login
de aluno e o restante do fluxo de autorização por matrícula entram
junto com o checkout. Todos os formulários (`login`, `leads`, logout)
são protegidos por CSRF (`gofiber/fiber/v2/middleware/csrf`, token
amarrado à sessão).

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
  server/       entrypoint HTTP
  migrate/      runner de migrations
  createadmin/  bootstrap do primeiro usuário admin
internal/
  config/     carregamento de config por ambiente (.env)
  database/   conexão MySQL via sqlx
  models/     entidades de domínio (User, Course, Lead)
  store/      acesso a dados (queries sqlx por entidade)
  auth/       hashing de senha (bcrypt) e sessão de login
  server/     app Fiber, middlewares (sessão, CSRF, role), rotas
  handlers/   handlers HTTP
migrations/   migrations SQL (golang-migrate)
web/
  templates/  views html/template (layout, partials, páginas, admin)
  static/     css/js/imagens
```

## Estado atual

Fase 0 (setup) e Fase 1 (site institucional + captura de leads) do
roadmap estão implementadas, com uma fatia da Fase 2 adiantada
(login/sessão) só o suficiente para proteger o painel admin. Ainda
faltam: checkout Mercado Pago, cadastro/login de aluno e autorização
por matrícula, LMS (área do aluno) e o restante do painel
administrativo (CRUD de cursos/módulos/aulas, gestão de matrículas).
