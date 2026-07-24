# Progress Academy — Especificação do Projeto

## 1. Visão geral

**Nome:** Progress Academy
**Descrição:** Plataforma de treinamentos e mentorias em tecnologia, com metodologia de ensino híbrido (aulas síncronas com instrutor + material assíncrono para formação).

**Objetivo do site:**
- Site institucional explicando a proposta, os cursos e a metodologia
- Captura de leads
- Checkout/pagamento integrado para matrícula
- Área do aluno (LMS) para acesso ao conteúdo assíncrono

**Cursos oferecidos:**
- Fullstack Developer
- Backend Developer
- Frontend Developer
- Excel
- Ciência de Dados

**Metodologia:** ensino híbrido — aulas online síncronas para tirar dúvidas com o instrutor + material assíncrono para formação (self-paced).

**Diferenciais:**
- Comunidade exclusiva para alunos (Discord)
- Contato direto com instrutores
- Acesso ao conteúdo por 1 ano a partir da matrícula
- Mentoria de carreira com especialista em RH (conforme grade do curso)
- Inglês instrumental para tecnologia (conforme grade do curso)

**Modelo de acesso:** self-paced — o aluno acessa o conteúdo a qualquer momento após a compra, sem turma com data fixa de início.

---

## 2. Stack técnica

| Camada | Tecnologia |
|---|---|
| Backend | Go + Fiber |
| Views | `html/template` (SSR) + HTMX para interatividade |
| Banco de dados | MySQL |
| Pagamento | Mercado Pago (cartão + PIX) |
| Vídeo | Embed YouTube/Vimeo não-listado (sem hospedagem própria) |
| Hospedagem | Plataforma gerenciada (Railway, Render ou Fly.io) |
| Autenticação | Sessão via cookie (Fiber session middleware) |

Não haverá frontend separado (SPA); toda a renderização é server-side.

---

## 3. Módulos do sistema

### 3.1 Site institucional (público)
- Home
- Sobre / Metodologia
- Página de cada curso (detalhes, grade, diferenciais, preço)
- Depoimentos/cases (opcional)
- Blog (opcional)
- Formulário de captura de lead (nome, e-mail, WhatsApp, curso de interesse)

### 3.2 Autenticação
- Cadastro e login (e-mail + senha, hash bcrypt)
- Sessão via cookie
- Recuperação de senha por e-mail
- Middleware de autorização por matrícula (logado **e** matriculado no curso específico)

### 3.3 Checkout / Pagamento
- Integração Mercado Pago (Checkout Pro como ponto de partida)
- Suporte a cartão e PIX
- Webhook do Mercado Pago para confirmação de pagamento
- Criação automática de matrícula (`enrollment`) após pagamento aprovado

### 3.4 Área do aluno (LMS)
- Dashboard com cursos matriculados e progresso
- Estrutura do curso: módulos → aulas (vídeo embed + material de apoio + marcação de conclusão)
- Cálculo de progresso percentual por curso
- Controle de expiração de acesso (1 ano a partir da matrícula)
- Liberação condicional de mentoria de carreira / inglês instrumental conforme grade do curso
- Acesso ao convite da comunidade no Discord

### 3.5 Painel administrativo
- CRUD de cursos, módulos e aulas
- Gestão de leads (funil: novo → contatado → matriculado → perdido)
- Gestão de matrículas e alunos
- Relatório simples de vendas e leads

---

## 4. Modelagem de dados (MySQL)

### `users`
| Campo | Tipo |
|---|---|
| id | PK |
| name | varchar |
| email | varchar (unique) |
| password_hash | varchar |
| role | enum(aluno, admin, instrutor) |
| created_at | timestamp |

### `courses`
| Campo | Tipo |
|---|---|
| id | PK |
| slug | varchar (unique) |
| title | varchar |
| description | text |
| price | decimal |
| track | enum(fullstack, backend, frontend, excel, data) |
| has_career_mentoring | boolean |
| has_english | boolean |
| duration_access_days | int (default 365) |

### `modules`
| Campo | Tipo |
|---|---|
| id | PK |
| course_id | FK → courses |
| title | varchar |
| order | int |

### `lessons`
| Campo | Tipo |
|---|---|
| id | PK |
| module_id | FK → modules |
| title | varchar |
| video_url | varchar |
| content_md | text |
| order | int |

### `leads`
| Campo | Tipo |
|---|---|
| id | PK |
| name | varchar |
| email | varchar |
| whatsapp | varchar |
| course_id | FK → courses (nullable) |
| status | enum(novo, contatado, matriculado, perdido) |
| created_at | timestamp |

### `enrollments`
| Campo | Tipo |
|---|---|
| id | PK |
| user_id | FK → users |
| course_id | FK → courses |
| purchased_at | timestamp |
| expires_at | timestamp |
| payment_id | FK → payments |
| status | enum(ativo, expirado, cancelado) |

### `lesson_progress`
| Campo | Tipo |
|---|---|
| id | PK |
| user_id | FK → users |
| lesson_id | FK → lessons |
| completed_at | timestamp |

### `payments`
| Campo | Tipo |
|---|---|
| id | PK |
| enrollment_id | FK → enrollments |
| mp_payment_id | varchar |
| amount | decimal |
| method | varchar |
| status | varchar |
| raw_payload | json |

---

## 5. Roadmap de implementação

### Fase 0 — Setup (3-5 dias)
- Estrutura do projeto Fiber (rotas, middlewares, config por ambiente)
- Conexão MySQL (sqlx ou GORM)
- Migrations (golang-migrate)
- Deploy inicial na plataforma escolhida + banco gerenciado

### Fase 1 — Site institucional + captura de leads (1-2 semanas)
- Páginas públicas (home, cursos, metodologia)
- Formulário de lead funcional
- Painel admin básico para visualizar leads

### Fase 2 — Autenticação + Checkout (1-2 semanas)
- Cadastro, login e sessão
- Integração Mercado Pago + webhook + criação automática de matrícula
- E-mail transacional de confirmação de compra

### Fase 3 — LMS / Área do aluno (2-3 semanas)
- CRUD de cursos/módulos/aulas no admin
- Dashboard do aluno, player de aula (embed), marcação de progresso
- Controle de expiração de acesso

### Fase 4 — Diferenciais (1 semana)
- Liberação condicional de mentoria/inglês por curso
- Convite (automático ou manual) para o Discord
- Ajustes de UX, SEO on-page, analytics

### Fase 5 — Polimento e lançamento
- Testes de carga leves
- Backup do banco
- Monitoramento (logs/erros)
- Domínio + SSL

---

## 6. Pontos em aberto / decisões futuras
- Definir se o convite do Discord será gerado via bot/API ou link fixo
- Definir provedor de e-mail transacional (ex: Resend, SendGrid, Amazon SES)
- Definir escolha entre `sqlx` e `GORM` para acesso ao banco
