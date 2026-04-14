package main

import (
	"database/sql"
	"log"
	"net/http"
)

type application struct {
	db *sql.DB
}

func main() {
	db, err := openDB("postgres://foodorder:foodorder@localhost:5432/foodorder?sslmode=disable")
	if err != nil {
		log.Fatalf("Cannot open database: %v", err)
	}
	defer db.Close()

	app := &application{db: db}

	mux := setupRoutes(app)

	log.Println("=== RESTAURANT ORDER MANAGEMENT API ===")
	log.Println("Server starting on :4000")
	log.Println()
	log.Println("=== User Endpoints ===")
	log.Println("  GET    /users")
	log.Println("  GET    /users/{id}")
	log.Println("  POST   /users")
	log.Println("  PUT    /users/{id}")
	log.Println("  DELETE /users/{id}")
	log.Println()
	log.Println("=== Category Endpoints ===")
	log.Println("  GET    /categories")
	log.Println("  GET    /categories/{id}")
	log.Println("  POST   /categories")
	log.Println("  PUT    /categories/{id}")
	log.Println("  DELETE /categories/{id}")
	log.Println()
	log.Println("=== Menu Item Endpoints ===")
	log.Println("  GET    /menu-items")
	log.Println("  GET    /menu-items/{id}")
	log.Println("  POST   /menu-items")
	log.Println("  PUT    /menu-items/{id}")
	log.Println("  DELETE /menu-items/{id}")
	log.Println()
	log.Println("=== Order Endpoints ===")
	log.Println("  GET    /orders")
	log.Println("  GET    /orders/{id}")
	log.Println("  POST   /orders")
	log.Println("  PUT    /orders/{id}/status")
	log.Println("  DELETE /orders/{id}")
	log.Println()
	log.Println("=== Order Item Endpoints ===")
	log.Println("  GET    /orders/{order_id}/items")
	log.Println("  POST   /orders/{order_id}/items")
	log.Println("  DELETE /orders/{order_id}/items/{item_id}")
	log.Println()
	log.Println("=== Utility ===")
	log.Println("  GET    /health")

	err = http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}
