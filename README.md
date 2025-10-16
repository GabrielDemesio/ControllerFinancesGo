# Controller Finances Go 💰

API REST para controle financeiro pessoal desenvolvida em Go, com suporte a gerenciamento de cartões de crédito, compras parceladas e faturas.

## 🚀 Funcionalidades

- ✅ Autenticação JWT
- ✅ Gerenciamento de usuários
- ✅ Cadastro de cartões de crédito
- ✅ Registro de compras parceladas
- ✅ Controle de faturas mensais
- ✅ Marcação de parcelas como pagas
- ✅ Rate limiting
- ✅ Health check endpoint

## 🛠️ Tecnologias

- **Go 1.24+**
- **PostgreSQL 16**
- **Docker & Docker Compose**
- **Chi Router** - HTTP router
- **pgx/v5** - PostgreSQL driver
- **golang-jwt** - JWT authentication
- **golang-migrate** - Database migrations

## 📋 Pré-requisitos

- Go 1.24 ou superior
- Docker e Docker Compose
- Make (opcional, mas recomendado)

## 🔧 Instalação e Configuração

### 1. Clone o repositório

```bash
git clone <repository-url>
cd ControllerFinancesGo
```

### 2. Inicie o banco de dados

```bash
make docker-up
```

Ou manualmente:

```bash
cd build && docker-compose up -d
```

### 3. Execute as migrations

```bash
make migrate-up
```

### 4. Configure as variáveis de ambiente

O arquivo `.env` já está configurado com valores padrão para desenvolvimento local:

```env
APP_ENV=dev
HTTP_ADDR=:8080
PG_DSN=postgres://postgres:postgres@localhost:5432/finances?sslmode=disable
JWT_SECRET=supersecret
RATE_LIMIT=60
```

**Nota**: O arquivo `.env` é carregado automaticamente pela aplicação usando `godotenv`.

### 5. Execute a aplicação

Agora você pode executar diretamente com:

```bash
go run ./cmd/api
```

Ou usando o Makefile:

```bash
make run
```

Ou compile e execute:

```bash
make build
./bin/api
```

## 📚 Comandos Make Disponíveis

```bash
make help           # Mostra todos os comandos disponíveis
make build          # Compila o binário da API
make run            # Executa a API localmente
make test           # Executa os testes
make migrate-up     # Executa as migrations
make migrate-down   # Reverte a última migration
make migrate-create NAME=nome_migration  # Cria uma nova migration
make docker-up      # Inicia os containers Docker
make docker-down    # Para os containers Docker
make docker-logs    # Mostra os logs do Docker
make clean          # Limpa artefatos de build
make deps           # Baixa as dependências
make fmt            # Formata o código
make lint           # Executa o linter
make swagger        # Gera a documentação Swagger
```

## 📖 Documentação da API (Swagger)

Após iniciar a aplicação, acesse a documentação interativa em:

**http://localhost:8080/swagger/index.html**

A documentação Swagger permite:
- ✅ Visualizar todos os endpoints disponíveis
- ✅ Testar as requisições diretamente no navegador
- ✅ Ver os modelos de dados (schemas)
- ✅ Autenticar com JWT Bearer token

### Regenerar Documentação Swagger

Se você modificar os comentários da API, regenere a documentação:

```bash
make swagger
```

## 🔌 Endpoints da API

### Autenticação

- `POST /api/v1/auth/register` - Registrar novo usuário
- `POST /api/v1/auth/login` - Login

### Cartões (requer autenticação)

- `GET /api/v1/cards` - Listar cartões
- `POST /api/v1/cards` - Criar novo cartão

### Compras (requer autenticação)

- `POST /api/v1/cards/{card_id}/purchases` - Registrar compra parcelada

### Faturas (requer autenticação)

- `GET /api/v1/cards/{card_id}/invoices?month=YYYY-MM` - Consultar fatura
- `POST /api/v1/cards/{card_id}/invoices/{month}/pay` - Pagar fatura

### Utilitários

- `GET /healthz` - Health check

## 📝 Exemplos de Uso

### Registrar usuário

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "João Silva",
    "email": "joao@example.com",
    "password": "senha123"
  }'
```

### Login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "joao@example.com",
    "password": "senha123"
  }'
```

### Criar cartão

```bash
curl -X POST http://localhost:8080/api/v1/cards \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <seu-token>" \
  -d '{
    "name": "Nubank",
    "last_4": "1234",
    "closing_day": 10,
    "due_day": 17
  }'
```

### Registrar compra parcelada

```bash
curl -X POST http://localhost:8080/api/v1/cards/1/purchases \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <seu-token>" \
  -d '{
    "product_name": "Notebook",
    "description": "Dell Inspiron",
    "total_cents": 300000,
    "installments": 12,
    "first_month": "2025-10"
  }'
```

## 🗂️ Estrutura do Projeto

```
.
├── cmd/
│   └── api/           # Entry point da aplicação
├── internal/
│   ├── app/           # Lógica de negócio (services)
│   ├── domain/        # Modelos e interfaces
│   └── infra/         # Infraestrutura
│       ├── auth/      # JWT authentication
│       ├── db/        # Database repositories
│       └── http/      # HTTP handlers e middleware
├── migrations/        # Database migrations
├── build/            # Docker configs
├── .env              # Variáveis de ambiente
├── Makefile          # Comandos úteis
└── README.md
```

## 🧪 Testes

```bash
make test
```

## 🐳 Docker

O projeto inclui configuração Docker completa:

```bash
# Iniciar todos os serviços
make docker-up

# Ver logs
make docker-logs

# Parar serviços
make docker-down
```

## 📄 Licença

Este projeto está sob a licença MIT.

## 👨‍💻 Autor

Gabriel

---

**Nota**: Este é um projeto de estudo/portfólio. Não use em produção sem as devidas configurações de segurança.
