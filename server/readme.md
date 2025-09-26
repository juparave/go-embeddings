# Product Embeddings Service

This service provides tools to fetch product data from an API, generate embeddings for products, and find related products using vector similarity. It is designed for developers working with product recommendation systems or search functionality.

## Features

- Fetch product data from a remote API.
- Generate embeddings for products using the Ollama embedding client.
- Find related products based on vector similarity.
- Search for products using embeddings.

## Prerequisites

- Go 1.23.1 or later
- SQLite (for local database storage)
- Environment variables configured in a `.env` file (see below).

## Setup

1. Clone the repository:
   ```bash
   git clone <repository-url>
   cd server
   ```

2. Install dependencies:
   ```bash
   go get ./...
   go mod tidy
   ```

3. Configure environment variables:
   - Copy the example `.env` file:
     ```bash
     cp .env.example .env
     ```
   - Edit `.env` to include your configuration:
     ```env
     PRODUCTS_API_URL=https://your-api-url.com/api/v1/products
     API_TOKEN=your-api-token
     OLLAMA_HOST=http://localhost:11434
     DATABASE_URL=file:database.db
     ```

4. Build the project:
   ```bash
   go build ./...
   ```

## Usage

### Fetch Products
Fetch product data from the configured API and store it in the local database:
```bash
go run cmd/cli/*.go --cmd fetch-products
```

### Create Embeddings
Generate embeddings for all products in the database:
```bash
go run cmd/cli/*.go --cmd create-embeddings
```

### Find Related Products
Find and set related products based on embeddings:
```bash
go run cmd/cli/*.go --cmd find-related-products
```

### Search for Products
Search for products using embeddings:
```bash
go run cmd/cli/*.go search -query "your search term"
```
Examples:
```bash
go run cmd/cli/*.go search -query sardinas
go run cmd/cli/*.go search -query "vino blanco"
go run cmd/cli/*.go search -query "tradicional alubias"
```

## Database

- The service uses SQLite for local storage.
- Database files:
  - `database.db`
  - `database.db-shm`
  - `database.db-wal`
- Inspect the database using SQLite:
  ```bash
  sqlite3 database.db
  sqlite> .tables
  ```

## Environment Variables

- `PRODUCTS_API_URL`: URL of the products API (required).
- `API_TOKEN`: API token for authentication (optional).
- `OLLAMA_HOST`: URL for the local Ollama server (optional, default: `http://localhost:11434`).
- `DATABASE_URL`: Path or connection string for the database (optional, default: `file:database.db`).

## Contributing

Contributions are welcome! Please fork the repository and submit a pull request.

## License

This project is licensed under the MIT License. See the `LICENSE` file for details.
