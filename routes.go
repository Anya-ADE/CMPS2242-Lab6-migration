package main

import "net/http"

func setupRoutes(app *application) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		app.writeJSON(w, http.StatusOK, envelope{"status": "available"}, nil)
	})

	mux.HandleFunc("GET /users", app.listUsers)
	mux.HandleFunc("GET /users/{id}", app.getUser)
	mux.HandleFunc("POST /users", app.createUser)
	mux.HandleFunc("PUT /users/{id}", app.updateUser)
	mux.HandleFunc("DELETE /users/{id}", app.deleteUser)

	mux.HandleFunc("GET /categories", app.listCategories)
	mux.HandleFunc("GET /categories/{id}", app.getCategory)
	mux.HandleFunc("POST /categories", app.createCategory)
	mux.HandleFunc("PUT /categories/{id}", app.updateCategory)
	mux.HandleFunc("DELETE /categories/{id}", app.deleteCategory)

	mux.HandleFunc("GET /menu-items", app.listMenuItems)
	mux.HandleFunc("GET /menu-items/{id}", app.getMenuItem)
	mux.HandleFunc("POST /menu-items", app.createMenuItem)
	mux.HandleFunc("PUT /menu-items/{id}", app.updateMenuItem)
	mux.HandleFunc("DELETE /menu-items/{id}", app.deleteMenuItem)

	mux.HandleFunc("GET /orders", app.listOrders)
	mux.HandleFunc("GET /orders/{id}", app.getOrder)
	mux.HandleFunc("POST /orders", app.createOrder)
	mux.HandleFunc("PUT /orders/{id}/status", app.updateOrderStatus)
	mux.HandleFunc("DELETE /orders/{id}", app.deleteOrder)

	mux.HandleFunc("GET /orders/{order_id}/items", app.listOrderItems)
	mux.HandleFunc("POST /orders/{order_id}/items", app.createOrderItem)
	mux.HandleFunc("DELETE /orders/{order_id}/items/{item_id}", app.deleteOrderItem)

	return mux
}
