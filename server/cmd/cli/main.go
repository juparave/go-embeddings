package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"server/internal/models"
	"server/pkg/database"
	"strings"

	"github.com/joho/godotenv"

	"github.com/milosgajdos/go-embeddings"
	"github.com/milosgajdos/go-embeddings/ollama"
)

var db *sql.DB

func main() {

	fmt.Println("Hello World")

	cmdPtr := flag.String("cmd", "", "Command to execute")

	searchCmd := flag.NewFlagSet("search", flag.ExitOnError)
	searchQueryPtr := searchCmd.String("query", "", "Search query")

	flag.Parse()

	db = database.Connect()
	fmt.Println(db)

	if *cmdPtr == "fetch-products" {
		fmt.Println("Will fetch products")
		fetchProducts()
	}

	if *cmdPtr == "create-embeddings" {
		fmt.Println("Will create product embeddings")
		createEmbeddingsWithOllama()
	}

	if *cmdPtr == "find-related-products" {
		fmt.Println("Will find related products")
		products := findAllProducts()
		for _, product := range products {
			findRelatedProducts(product.Model, product.ID)
		}
	}

	if len(os.Args) > 1 && os.Args[1] == "search" {
		fmt.Println("Will search for a product")
		searchCmd.Parse(os.Args[2:])
		searchProduct(searchQueryPtr)
	}

}

const productsApiEnvKey = "PRODUCTS_API_URL"

func init() {
	// Load .env if present; ignore error in production environments
	_ = godotenv.Load()
	// Ensure PRODUCTS_API_URL is set. Fail fast so we never hardcode the URL in source.
	if v := os.Getenv(productsApiEnvKey); v == "" {
		fmt.Fprintf(os.Stderr, "environment variable %s is not set; please add it to .env or export it\n", productsApiEnvKey)
		os.Exit(1)
	}
}

// getProductsApiUrl returns the products API URL from the environment.
func getProductsApiUrl() string {
	return os.Getenv(productsApiEnvKey)
}

func fetchProducts() {
	fmt.Println("Fetching products")

	// Fetch products from the API
	resp, err := http.Get(getProductsApiUrl())
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to fetch products: %s\n", err)
		os.Exit(1)
	}

	type Response struct {
		Data []models.Product `json:"data"`
	}

	var response Response
	json.NewDecoder(resp.Body).Decode(&response)

	for _, product := range response.Data {
		if product.IsDisabled {
			continue
		}
		fmt.Println("Product model:", product.Model)
		db.Exec("INSERT INTO products (id, model, name, description) VALUES (?, ?, ?, ?)", product.ID, product.Model, product.Name, product.Description)
	}
}

func findAllProducts() []models.Product {
	var products []models.Product
	rows, err := db.Query("SELECT id, model, name, description FROM products")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to fetch products: %s\n", err)
		os.Exit(1)
	}
	defer rows.Close()
	for rows.Next() {
		var product models.Product
		if err := rows.Scan(&product.ID, &product.Model, &product.Name, &product.Description); err != nil {
			fmt.Fprintf(os.Stderr, "failed to scan product: %s\n", err)
			os.Exit(1)
		}
		products = append(products, product)
	}
	return products
}

// var ollamaModel = "mxbai-embed-large" // embedding model
var ollamaModel = "jina/jina-embeddings-v2-base-es" // https://ollama.com/jina/jina-embeddings-v2-base-es

// createEmbeddingsWithOllama
// ref: https://ollama.com/blog/embedding-models
// ref: https://github.com/milosgajdos/go-embeddings/blob/main/cmd/ollama/main.go
func createEmbeddingsWithOllama() {

	c := ollama.NewClient()

	// get products from the database
	products := findAllProducts()

	for _, product := range products {
		prompt := fmt.Sprintf("%s %s", product.Name, product.Description)
		embReq := &ollama.EmbeddingRequest{
			Prompt: prompt,
			Model:  ollamaModel,
		}
		embs, err := c.Embed(context.Background(), embReq)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to fetch embeddings: %s\n", err)
			os.Exit(1)
		}
		fmt.Printf("got %d embeddings for %s\n", len(embs[0].Vector), product.Name)
		if len(embs[0].Vector) != 768 {
			// incomplete embeddings
			fmt.Fprintf(os.Stderr, "incomplete embeddings for %s, skipping\n", product.Name)
			continue
		}
		// convert embeddings to json
		jsonEmbs, err := json.Marshal(embs[0].ToFloat32())
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to marshal embeddings: %s\n", err)
			os.Exit(1)
		}
		// update the product with embeddings
		_, err = db.Exec("UPDATE products SET embedding = vector32(?) WHERE id = ?",
			string(jsonEmbs),
			product.ID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to insert embeddings: %s\n", err)
			os.Exit(1)
		}
	}
}

func createEmbeddings(s string) []*embeddings.Embedding {
	c := ollama.NewClient()

	embReq := &ollama.EmbeddingRequest{
		Prompt: s,
		Model:  ollamaModel,
	}
	embs, err := c.Embed(context.Background(), embReq)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to fetch embeddings: %s\n", err)
		os.Exit(1)
	}
	return embs

}

func findRelatedProducts(productModel, productID string) {
	// First verify the product has embeddings
	var hasEmbedding bool
	err := db.QueryRow("SELECT EXISTS(SELECT embedding FROM products WHERE id = ?)", productID).Scan(&hasEmbedding)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to check embeddings: %s\n", err)
		os.Exit(1)
	}
	if !hasEmbedding {
		fmt.Printf("No embeddings found for product ID: %s\n", productID)
		return
	}

	// will limit to only 5 related products
	query := `
	SELECT
		products.id, products.name, products.model
	FROM
		vector_top_k('products_embeddings_idx', (SELECT embedding FROM products WHERE id = ?), 6) as vector
	JOIN
		products ON products.rowid = vector.id
	WHERE
		products.id != ?
	LIMIT 5
	`

	rows, err := db.Query(query, productID, productID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to fetch related products: %s\n", err)
		os.Exit(1)
	}
	defer rows.Close()

	fmt.Printf("Related products for '%s':\n", productModel)

	var relatedArray []string
	for rows.Next() {
		var id, name, model string
		if err := rows.Scan(&id, &name, &model); err != nil {
			fmt.Fprintf(os.Stderr, "failed to scan product: %s\n", err)
			os.Exit(1)
		}
		fmt.Println(name)
		relatedArray = append(relatedArray, model)
	}
	// convert relatedArray to comma separated string
	related := strings.Join(relatedArray, ",")
	// update the related products
	db.Exec("UPDATE products SET related_products = ? WHERE id = ?", string(related), productID)
}

func searchProduct(q *string) []models.Product {
	// create query embedding
	embedding := createEmbeddings(*q)

	/// using vector_top_k to get related products
	query := `
	SELECT
		products.id, products.name, products.model
	FROM
		vector_top_k('products_embeddings_idx', ?, 6) as vector
	JOIN
		products ON products.rowid = vector.id
	LIMIT 5
	`

	/// using vector_distance_cos to get related products
	// query = `
	// SELECT
	// 	products.id, products.name, products.model
	// FROM
	// 	products
	// ORDER BY
	// 	vector_distance_cos(products.embedding, ?)
	// LIMIT 10
	// `

	// convert embedding to string
	emb := fmt.Sprintf("%v", embedding[0].Vector)
	// remove spaces and replace with commas
	emb = strings.Replace(emb, " ", ",", -1)
	rows, err := db.Query(query, emb)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to fetch related products: %s\n", err)
		os.Exit(1)
	}
	defer rows.Close()

	var products []models.Product
	var relatedArray []string
	for rows.Next() {
		var id, name, model string
		if err := rows.Scan(&id, &name, &model); err != nil {
			fmt.Fprintf(os.Stderr, "failed to scan product: %s\n", err)
			os.Exit(1)
		}
		fmt.Println(name)
		relatedArray = append(relatedArray, model)
		products = append(products, models.Product{ID: id, Name: name, Model: model})
	}
	// convert relatedArray to comma separated string
	related := strings.Join(relatedArray, ",")

	fmt.Println(related)

	return products
}
