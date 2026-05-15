# Rate Limiter (Go)

Middleware de rate limiting para serviços HTTP, com persistência em Redis, limitação por IP ou token (`API_KEY`) e bloqueio temporário após exceder o limite.

## Arquitetura

```
cmd/server/main.go          → bootstrap HTTP + Redis
internal/middleware/        → camada HTTP (desacoplada)
internal/limiter/           → regras de negócio
internal/storage/           → contrato Strategy
internal/storage/redis/     → implementação Redis (produção)
internal/storage/memory/    → implementação em memória (testes / exemplo)
internal/config/            → variáveis de ambiente / .env
```

O padrão **Strategy** está em `internal/storage.Strategy`. Para trocar o Redis por outro backend (memória, DynamoDB, etc.), implemente a interface e injete a nova estratégia em `limiter.NewService` no `main`.

## Regras de negócio

| Cenário | Comportamento |
|--------|----------------|
| Sem header `API_KEY` | Limite por IP (`IP_LIMIT_PER_SECOND`) |
| Com `API_KEY` configurado em `TOKEN_LIMITS` | Limite do token **substitui** o do IP |
| Com `API_KEY` desconhecido | Fallback para limite por IP |
| Limite excedido | HTTP **429** + mensagem fixa + bloqueio por `BLOCK_DURATION_SECONDS` |
| Durante bloqueio | Todas as requisições rejeitadas com **429** |

Mensagem de bloqueio (corpo exato):

```text
you have reached the maximum number of requests or actions allowed within a certain time frame
```

Header do token:

```http
API_KEY: <TOKEN>
```

## Configuração

Copie o exemplo e ajuste:

```bash
cp .env.example .env
```

| Variável | Descrição | Padrão |
|----------|-----------|--------|
| `PORT` | Porta HTTP | `8080` |
| `IP_LIMIT_PER_SECOND` | Máx. req/s por IP | `10` |
| `BLOCK_DURATION_SECONDS` | Tempo de bloqueio após excesso | `300` (5 min) |
| `RATE_WINDOW_SECONDS` | Janela de contagem | `1` |
| `TOKEN_LIMITS` | `token:limite` separados por vírgula | vazio |
| `REDIS_ADDR` | Endereço Redis | `localhost:6379` |
| `REDIS_PASSWORD` | Senha Redis | vazio |
| `REDIS_DB` | Índice Redis | `0` |

Exemplo de precedência token > IP:

```env
IP_LIMIT_PER_SECOND=10
TOKEN_LIMITS=premium:100
```

Requisições com `API_KEY: premium` usam 100 req/s; demais IPs usam 10 req/s.

## Executar com Docker Compose

```bash
docker compose up --build
```

- API: http://localhost:8080
- Health: http://localhost:8080/health
- Redis: `localhost:6379`

### Testes automatizados (via Docker)

```bash
docker compose run --rm test
```

Ou localmente (com Go instalado):

```bash
go test ./... -count=1
```

## Testar manualmente

```bash
# Sem token (limite por IP)
for i in $(seq 1 12); do curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080/; done

# Com token premium (limite maior)
curl -H "API_KEY: premium" http://localhost:8080/
```

Após exceder o limite, a resposta será `429` com a mensagem configurada até o fim do período de bloqueio.

## Trocar a estratégia de persistência

1. Crie um pacote que implemente `storage.Strategy`:

```go
type Strategy interface {
    IsBlocked(ctx context.Context, key string) (bool, error)
    SetBlock(ctx context.Context, key string, durationSeconds int) error
    AllowRequest(ctx context.Context, key string, limit int, windowSeconds int) (allowed bool, err error)
    Close() error
}
```

2. Em `cmd/server/main.go`, substitua `redisstore.NewStore(...)` pela sua implementação.
3. O middleware e o `limiter.Service` permanecem inalterados.

## Endpoints

| Rota | Descrição |
|------|-----------|
| `GET /` | Resposta simples (passa pelo rate limiter) |
| `GET /health` | Health check (passa pelo rate limiter) |

## Estrutura do repositório

```text
.
├── cmd/server/
├── internal/
│   ├── config/
│   ├── limiter/
│   ├── middleware/
│   └── storage/
│       └── redis/
├── Dockerfile
├── docker-compose.yaml
├── .env.example
└── README.md
```
