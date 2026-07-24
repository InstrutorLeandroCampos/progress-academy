# Progress Academy — Design System

## 0. Conceito

O terminal é a metáfora central: é o primeiro lugar onde todo desenvolvedor aprende a pensar. O site deve parecer uma extensão desse ambiente — preto e branco, monoespaçado, direto ao ponto, sem enfeite. Simplicidade não é ausência de personalidade: é disciplina.

**Princípio central:** cada elemento de UI deve parecer que "poderia rodar num shell". Prompts, colchetes, cursores piscando e hairlines fazem o trabalho que gradientes e sombras fariam em outro projeto.

---

## 1. Paleta de cores

Predominantemente preto e branco. Um único acento (verde fósforo) é usado com extrema economia — só em CTAs primários, estados de sucesso e o cursor piscante. Vermelho só aparece em erro.

| Token | Hex | Uso |
|---|---|---|
| `--ink-900` | `#0A0A0A` | Preto terminal — fundo em dark mode, texto em light mode |
| `--paper-000` | `#F7F6F2` | Branco papel (levemente quente, não é branco puro de tela) — fundo em light mode |
| `--gray-600` | `#8A8D85` | Texto secundário, placeholders |
| `--gray-300` | `#D8D7D0` | Bordas hairline em light mode |
| `--gray-800` | `#2A2B28` | Bordas hairline em dark mode |
| `--signal-green` | `#39D98A` | Acento único — CTA primário, sucesso, cursor. Usar com moderação extrema |
| `--signal-red` | `#FF5F56` | Erro apenas |

**Regra de uso do acento:** se mais de um elemento na tela usa `--signal-green` ao mesmo tempo fora do cursor piscante, é sinal de que está sendo usado demais. Ele deve ser raro o suficiente para ainda chamar atenção.

**Modo padrão:** dark mode (fundo `--ink-900`, texto `--paper-000`) é o modo primário da marca — reforça a metáfora do terminal. Light mode é suportado como alternativa (fundo `--paper-000`, texto `--ink-900`), útil para páginas de leitura longa (blog, materiais).

---

## 2. Tipografia

Duas famílias, três papéis:

| Papel | Fonte | Peso | Uso |
|---|---|---|---|
| Display / UI | JetBrains Mono | 700 (bold) | Headlines, botões, navegação, labels de curso |
| Corpo de texto | Inter | 400 / 500 | Parágrafos longos — descrição de curso, blog, texto institucional |
| Utilitário / dado | JetBrains Mono | 400 | Preços, badges, breadcrumbs tipo prompt, código, timestamps |

**Por que misturar:** mono 100% do tempo cansa a leitura em blocos longos de texto. Mono carrega a personalidade (títulos, interface); Inter garante legibilidade no corpo. A troca de fonte entre título e parágrafo já comunica hierarquia sem precisar de cor.

**Escala tipográfica:**

| Nível | Tamanho | Peso | Fonte |
|---|---|---|---|
| Display (hero) | 56px / 1.05 | 700 | JetBrains Mono |
| H1 | 40px / 1.1 | 700 | JetBrains Mono |
| H2 | 28px / 1.2 | 700 | JetBrains Mono |
| H3 | 20px / 1.3 | 700 | JetBrains Mono |
| Body | 17px / 1.65 | 400 | Inter |
| Body small | 15px / 1.6 | 400 | Inter |
| Label / mono UI | 13px / 1.4 | 500 | JetBrains Mono |
| Caption | 12px / 1.4 | 400 | JetBrains Mono |

Sempre `sentence case` — nunca ALL CAPS nem Title Case, exceto o próprio prompt (`$`, `>`) que é decorativo, não texto.

---

## 3. Grid, espaçamento e forma

- Grid base de 8px para todo espaçamento vertical e horizontal
- Container principal: 1200px, com margens que respiram (mín. 24px nas laterais em mobile)
- Bordas: sempre hairline de 1px, nunca sombra. `--ink-900`/`--paper-000` conforme o modo
- Cantos: praticamente retos. `border-radius: 2px` em botões e inputs (o suficiente pra não cortar o dedo, pouco o bastante pra não perder a aresta do terminal). Cards e janelas: `0px` (retângulo puro)
- Divisores: usar regra `─` (linha hairline), nunca gradiente de fade

---

## 4. Componentes

### 4.1 Janela de terminal (elemento de assinatura)
Container recorrente que emoldura conteúdo-chave (hero, exemplos de código, depoimentos): barra superior fina com três pontos (● ● ●) à esquerda e um título de "processo" à direita (ex: `progress-academy — zsh — 120×32`). Conteúdo dentro tem padding generoso e fonte mono.

### 4.2 Botões
- **Primário:** fundo `--ink-900` (ou `--signal-green` só na CTA mais importante da página, ex. "Matricular"), texto contrastante, fonte mono bold, `[ ]` opcional ao redor do texto em hover (`[ Matricular ]`)
- **Secundário:** fundo transparente, borda hairline, texto normal
- **Ghost/link:** sem borda, sublinhado tracejado que vira sólido no hover
- Nunca mais de um botão `--signal-green` visível por vez na tela

### 4.3 Prompt / eyebrow
Antes de títulos de seção, usar um prefixo tipo prompt: `$ cursos`, `> metodologia`, `~/sobre`. É o substituto do "eyebrow label" genérico — aqui ele tem função real (localização/contexto), não é decoração.

### 4.4 Cards de curso
Retângulo com borda hairline, sem sombra. Header em mono (nome do curso + ícone de trilha), corpo em Inter (descrição curta), footer em mono (preço + duração de acesso). Hover: a borda muda de `--gray-300` para `--ink-900` (ou verde, se for o card em destaque) — sem elevação, sem sombra.

### 4.5 Inputs e formulário (captura de lead / checkout)
Campo com borda hairline, fundo levemente destacado do body. Label em mono acima do campo, nunca placeholder-only. Foco: borda muda para `--signal-green`, sem glow/blur — só a cor da borda.

### 4.6 Navegação
Barra fixa, fundo sólido (não translúcido), fonte mono, itens separados por `/` em vez de espaçamento genérico (`cursos / metodologia / comunidade / entrar`).

### 4.7 Cursor piscante
Bloco `▮` que pisca em intervalo de 1s. Usado no fim de headlines (efeito "digitando") e como indicador de "novo"/"ao vivo" em badges. É o único elemento animado por padrão — respeita `prefers-reduced-motion` (desliga o piscar, mantém o bloco estático).

---

## 5. Motion

- **Único movimento de marca:** o cursor piscante e o efeito de "digitação" do headline no carregamento da hero (uma vez, não repete)
- Hover: transições de 120–150ms, só em cor de borda/texto — nunca scale, nunca shadow
- Nada de parallax, nada de scroll-reveal decorativo. Se animar, tem que representar algo (digitar, processar, carregar) — não decorar

---

## 6. Voz e tom

- Direto, como um README bem escrito: frase curta, verbo primeiro
- Nunca "clique aqui" — o texto do link já diz pra onde vai (`ver grade do curso`, não `saiba mais`)
- CTAs no imperativo: `matricular`, `falar com instrutor`, `entrar na comunidade`
- Erros de formulário falam o que aconteceu e o que fazer, sem "ops!" nem desculpa
- Sem jargão de marketing (nunca "revolucionário", "透明", "sinergia") — o público é técnico, trata como tal

---

## 7. Acessibilidade

- Contraste mínimo AA em qualquer combinação de texto/fundo (preto puro sobre branco papel passa com folga; cuidado ao usar `--gray-600` sobre `--paper-000` — testar)
- Foco de teclado sempre visível (borda `--signal-green`, nunca `outline: none` sem substituto)
- Cursor piscante e efeito de digitação respeitam `prefers-reduced-motion: reduce`
- Fonte mono em blocos longos de texto é evitada (por isso o corpo usa Inter, não JetBrains Mono)

---

## 8. O que evitar

- Gradientes, sombras, blur, glow — nada disso existe num terminal real
- Emojis na interface (ícones, se necessários, em traço fino monocromático)
- Verde usado como cor decorativa recorrente — ele é sinal, não paleta
- Cantos muito arredondados — quebra a metáfora de grid de caracteres
