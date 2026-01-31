# Transaction API

API REST para gerenciamento de contas e transações, desenvolvida em Go.

## Descrição

Esta API permite:
- Criar e consultar contas de clientes
- Registrar transações vinculadas a contas
- Gerenciar diferentes tipos de operações (compra, compra parcelada, saque e pagamento)

## Tipos de Operação

| ID | Descrição | Tipo |
|----|-----------|------|
| 1 | PURCHASE | Débito (valor negativo) |
| 2 | INSTALLMENT PURCHASE | Débito (valor negativo) |
| 3 | WITHDRAWAL | Débito (valor negativo) |
| 4 | PAYMENT | Crédito (valor positivo) |

## Requisitos

- Go 1.21 ou superior
- PostgreSQL 17
- Docker e Docker Compose (recomendado)

## Como Executar

### Localmente (com PostgreSQL)

1. Clone o repositório

2. Configure o PostgreSQL:
```bash
# Criar database
createdb pismo

# Executar migrations
psql -d pismo -f internal/infrastructure/database/migrations/001_init_schema.sql
```

3. Configure as variáveis de ambiente (ou use os valores padrão):
```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=pismo
export DB_PASSWORD=pismo123
export DB_NAME=pismo
export DB_SSLMODE=disable
```

4. Baixe as dependências:
```bash
go mod download
```

5. Execute o projeto:
```bash
go run cmd/main.go
```

A API estará disponível em `http://localhost:8080`

### Com Docker (Recomendado)

A forma mais simples de executar o projeto é usando Docker Compose, que já configura PostgreSQL e a aplicação:

```bash
docker-compose up --build
```

O Docker Compose irá:
- Criar e configurar o banco PostgreSQL
- Executar as migrations automaticamente
- Iniciar a aplicação na porta 8080

Para parar:
```bash
docker-compose down
```

Para limpar dados do banco:
```bash
docker-compose down -v
```

## Executar Testes

```bash
go test ./...
```

## Endpoints da API

### Criar Conta
```http
POST /accounts
Content-Type: application/json

{
  "document_number": "12345678900"
}
```

**Resposta:**
```json
{
  "account_id": 1,
  "document_number": "12345678900"
}
```

### Buscar Conta
```http
GET /accounts/:accountId
```

**Resposta:**
```json
{
  "account_id": 1,
  "document_number": "12345678900"
}
```

### Criar Transação
```http
POST /transactions
Content-Type: application/json

{
  "account_id": 1,
  "operation_type_id": 4,
  "amount": 123.45
}
```

**Resposta:**
```json
{
  "transaction_id": 1,
  "account_id": 1,
  "operation_type_id": 4,
  "amount": 123.45,
  "event_date": "2024-01-01T10:00:00Z"
}
```

## Documentação da API (Swagger)

Após iniciar a aplicação, a documentação Swagger estará disponível em:
```
http://localhost:8080/swagger/index.html
```

## Estrutura do Projeto

```
.
├── cmd/
│   └── main.go                          # Entry point da aplicação
├── internal/
│   ├── handler/                         # HTTP handlers (Gin)
│   ├── model/                           # Domain models
│   ├── repository/                      # PostgreSQL repositories
│   │   ├── account_repository.go
│   │   ├── transaction_repository.go
│   │   └── operation_type_repository.go
│   ├── router/                          # Route configuration
│   ├── service/                         # Business logic
│   └── infrastructure/
│       └── database/
│           ├── postgres.go              # DB connection
│           └── migrations/              # SQL migrations
├── docs/                                # Swagger documentation
├── docker-compose.yml                   # Docker Compose configuration
├── Dockerfile                           # Docker configuration
├── go.mod                               # Go dependencies
└── README.md
```

## Tecnologias Utilizadas

- **Go 1.21**: Linguagem de programação
- **Gin**: Web framework
- **PostgreSQL 15**: Banco de dados relacional
- **database/sql + lib/pq**: Driver PostgreSQL nativo
- **Swagger**: Documentação da API
- **Docker**: Containerização

## Arquitetura

O projeto segue uma arquitetura em camadas simples e direta:

- **Handler**: Recebe requisições HTTP, valida input e delega ao Service
- **Service**: Contém regras de negócio e orquestra Repositories
- **Repository**: Persistência de dados com PostgreSQL
- **Infrastructure**: Configuração de database e recursos externos
