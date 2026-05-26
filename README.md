# URL Shortener

Serviço de encurtamento de URLs construído em Go, com armazenamento em Redis e API HTTP.

## Objetivo

Receber uma URL completa via requisição HTTP e retornar um código curto de 8 caracteres. O código pode ser usado para recuperar o endereço original.

## Tecnologias

| Tecnologia | Versão | Uso |
| --- | --- | --- |
| [Go](https://go.dev) | 1.22+ | Linguagem principal |
| [Redis](https://redis.io) | 7+ | Armazenamento dos pares código → URL |
| [go-chi/chi](https://github.com/go-chi/chi) | v5 | Roteador HTTP |
| [redis/go-redis](https://github.com/redis/go-redis) | v9 | Cliente Redis para Go |

## Estrutura

```text
.
├── main.go                    # Entrypoint — inicializa Redis, handler e servidor HTTP
├── api/
│   ├── api.go                 # Roteador e helper sendJSON
│   └── getShortenedURL.go     # Handlers POST /api/shorten e GET /{code}
└── repository/
    ├── redis.go               # Interface IRedis e implementação com Redis (HSet/HGet)
    └── genCode.go             # Geração de código aleatório de 8 caracteres
```

## Pré-requisitos

- Go 1.22 ou superior
- Redis rodando em `localhost:6379`

Para subir o Redis localmente com Docker:

```bash
docker run -d -p 6379:6379 redis:7
```

## Comandos essenciais

### Instalar dependências

```bash
go mod tidy
```

### Rodar o servidor

```bash
go run main.go
```

O servidor sobe na porta `:8080`.

## Endpoints

### `POST /api/shorten`

Encurta uma URL.

**Body:**

```json
{ "url": "https://exemplo.com/pagina-muito-longa" }
```

**Resposta `201`:**

```json
{ "data": { "code": "aB3xYz9W" } }
```

### `GET /{code}`

Retorna a URL completa associada ao código.

**Resposta `200`:**

```json
{ "data": { "full_url": "https://exemplo.com/pagina-muito-longa" } }
```

**Resposta `404`:**

```json
{ "error": "url not found" }
```

## Exemplo de uso

```bash
# Encurtar uma URL
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://go.dev/doc/effective_go"}'

# Buscar a URL original pelo código retornado
curl http://localhost:8080/aB3xYz9W
```
