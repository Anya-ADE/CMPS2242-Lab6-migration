package main

import (
	"context"
	"net/http"
	"time"
)

func (app *application) listOrderItems(w http.ResponseWriter, r *http.Request) {
	orderID, err := parseID(r, "order_id")
	if err != nil || orderID < 1 {
		app.notFound(w)
		return
	}

	query := `SELECT id, order_id, menu_item_id, quantity, price, subtotal, created_at 
              FROM order_items WHERE order_id = $1`
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query, orderID)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var items []OrderItem
	for rows.Next() {
		var oi OrderItem
		err := rows.Scan(&oi.ID, &oi.OrderID, &oi.MenuItemID, &oi.Quantity, &oi.Price, &oi.Subtotal, &oi.CreatedAt)
		if err != nil {
			app.serverError(w, err)
			return
		}
		items = append(items, oi)
	}

	app.writeJSON(w, http.StatusOK, envelope{"order_items": items}, nil)
}

func (app *application) createOrderItem(w http.ResponseWriter, r *http.Request) {
	orderID, err := parseID(r, "order_id")
	if err != nil || orderID < 1 {
		app.notFound(w)
		return
	}

	var input struct {
		MenuItemID int64   `json:"menu_item_id"`
		Quantity   int     `json:"quantity"`
		Price      float64 `json:"price"`
	}

	err = app.readJSON(w, r, &input)
	if err != nil {
		app.badRequest(w, err.Error())
		return
	}

	query := `INSERT INTO order_items (order_id, menu_item_id, quantity, price, subtotal) 
              VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at`

	subtotal := float64(input.Quantity) * input.Price
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var oi OrderItem
	err = app.db.QueryRowContext(ctx, query, orderID, input.MenuItemID, input.Quantity, input.Price, subtotal).Scan(&oi.ID, &oi.CreatedAt)
	if err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusCreated, envelope{"order_item": oi}, nil)
}

func (app *application) deleteOrderItem(w http.ResponseWriter, r *http.Request) {
	itemID, err := parseID(r, "item_id")
	if err != nil || itemID < 1 {
		app.notFound(w)
		return
	}

	query := `DELETE FROM order_items WHERE id = $1`
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	_, err = app.db.ExecContext(ctx, query, itemID)
	if err != nil {
		app.serverError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
