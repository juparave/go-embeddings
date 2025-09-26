
# Developer notes (server)

Short notes and tips for local development of the `server` service.

## Requirements

- Go (the project uses `go 1.23.1` as declared in `go.mod`)
- `git` and a working shell

## Quick start

1. From the repo root, work inside the `server/` folder:

```bash
cd /path/to/repo/server
```

2. Install modules and tools (one-time):

```bash
go get ./...
go mod tidy
```

3. Provide configuration via environment variables (see below) and build/run:

```bash
# copy or create a .env locally (server/.env is gitignored)
cp .env.example .env

# build
go build ./...

# run the CLI — example: fetch products
./cmd/cli/cli -cmd=fetch-products
```

You can also run with `go run` while developing:

```bash
go run ./cmd/cli -cmd=fetch-products
```

## Environment / .env

This project loads environment variables from a `.env` file in `server/` (via `github.com/joho/godotenv`) during development. The app requires the following keys:

- `PRODUCTS_API_URL` — URL of the products API (this must be set; the app exits if missing)
- `API_TOKEN` — API token used by other tooling or scripts (if applicable)
 - `OLLAMA_HOST` — optional: URL for a local Ollama server (used for embeddings). Default: `http://localhost:11434` if you run Ollama locally.
 - `DATABASE_URL` — optional: override the database path/connection string. Default is a local SQLite file `file:database.db`.

server/.env is included in `.gitignore`. Use `server/.env.example` as a template and keep the real `.env` local-only.

Example (`server/.env.example`):

```env
PRODUCTS_API_URL=
API_TOKEN=
```

You can also export variables inline when running:

```bash
PRODUCTS_API_URL=https://staging.example.com/api/v1/products go run ./cmd/cli -cmd=fetch-products
```

## Common CLI commands

- Fetch products from configured remote API and store in local DB:
    - `-cmd=fetch-products`
- Create embeddings for all products (uses Ollama embedding client):
    - `-cmd=create-embeddings`
- Find related products for all entries:
    - `-cmd=find-related-products`
- Search for a product (uses `search` flag):
    - `search -query="your query"` (this is a subcommand style invocation — see `main.go`)

Examples:

```bash
go run ./cmd/cli -cmd=fetch-products
go run ./cmd/cli -cmd=create-embeddings
go run ./cmd/cli -cmd=find-related-products

# Run the search subcommand:
go run ./cmd/cli search -query="blue jacket"
```

## Database

- The local SQLite DB files are in `server/`:
    - `database.db`, `database.db-shm`, `database.db-wal`
- You can inspect the DB with `sqlite3` or any SQLite GUI. Example:

```bash
sqlite3 database.db
sqlite> .tables
```

## Embeddings

- The code uses an Ollama client to create embeddings (`internal/ollama` via `go-embeddings`). See `createEmbeddingsWithOllama()` in `cmd/cli/main.go`.
- The model name is set in source (change there if you want a different model). Embeddings are stored in the `products.embedding` column as a JSON vector.

## Tools / formatting / vet

- Format and imports:

```bash
gofmt -s -w .
goimports -w .
```

- Static checks:

```bash
go vet ./...
```

## Development workflow tips

- Use `entr` to watch files and re-run commands. Example (from the project):

```bash
# the project includes an example usage of entr
<<< cmd/cli/main.go entr -cc go run cmd/cli/*.go
```

## Troubleshooting

- Missing `PRODUCTS_API_URL`: the program now exits early with a clear message. Set the env var or add it to `.env`.
- HTTP errors when fetching products: check that `PRODUCTS_API_URL` is reachable and the token (if any) is valid.
- Embedding errors: ensure your Ollama client is reachable and the configured model is available.

If you want, I can:

- Add `server/.env.example` (I've created a template in the repo)
- Add a `Makefile` or `mage` tasks for common commands
- Add a small test that validates `getProductsApiUrl()` and config loading

Reference
- Embeddings primer: https://ollama.com/blog/embedding-models
- LibSQL/Turso driver used in this project: https://github.com/tursodatabase/libsql-client-go

