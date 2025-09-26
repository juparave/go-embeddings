package database

// ref: https://github.com/tursodatabase/libsql-client-go/blob/main/examples/sql/counter/main.go

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	// import the libsql driver
	_ "github.com/tursodatabase/go-libsql"
)

func pingContext(ctx context.Context, db *sql.DB) {
	err := db.PingContext(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to ping db: %s", err)
		os.Exit(1)
	}
}

func exec(ctx context.Context, db *sql.DB, stmt string, args ...any) sql.Result {
	res, err := db.ExecContext(ctx, stmt, args...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to execute statement %s: %s", stmt, err)
		os.Exit(1)
	}
	return res
}

func query(ctx context.Context, db *sql.DB, stmt string, args ...any) *sql.Rows {
	res, err := db.QueryContext(ctx, stmt, args...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to execute query %s: %s", stmt, err)
		os.Exit(1)
	}
	return res
}

// Connect to the database
func Connect() *sql.DB {
	// Connect to the database
	dbPath := "file:database.db"
	/// using `turso dev --db-file database.db`
	// dbPath := "http://localhost:8080"
	db, err := sql.Open("libsql", dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to open db %s: %v\n", dbPath, err)
		log.Fatal(err)
	}
	ctx := context.Background()

	pingContext(ctx, db)

	// ref: https://youtu.be/w0FTWcuyliA?si=61ZdtUy3fYU2Ihap&t=410
	// using ollama model `mxbai-embed-large` to create embeddings, embeddings size is `1024`
	// using ollama model jina-embeddings-v2-base-es, embeddings size is `768`
	exec(ctx, db, "CREATE TABLE IF NOT EXISTS products(id TEXT, model TEXT, name TEXT, description TEXT, related_products TEXT, embedding F32_BLOB(768), PRIMARY KEY(id))")
	exec(ctx, db, "CREATE INDEX IF NOT EXISTS products_id_idx ON products(id)")
	exec(ctx, db, "CREATE INDEX IF NOT EXISTS products_embeddings_idx ON products(libsql_vector_idx(embedding))")

	return db
}
