package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"
)

func (app *application) listOrders(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id, user_id, order_date, total_amount, status, payment_method, delivery_address FROM orders ORDER BY id DESC`
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var orders []Order
	for rows.Next() {
		var o Order
		var userID sql.NullInt64
		err := rows.Scan(&o.ID, &userID, &o.OrderDate, &o.TotalAmount, &o.Status, &o.PaymentMethod, &o.DeliveryAddress)
		if err != nil {
			app.serverError(w, err)
			return
		}
		if userID.Valid {
			o.UserID = &userID.Int64
		}
		orders = append(orders, o)
	}

	app.writeJSON(w, http.StatusOK, envelope{"orders": orders}, nil)
}

func (app *application) getOrder(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	query := `SELECT id, user_id, order_date, total_amount, status, payment_method, delivery_address FROM orders WHERE id = $1`
	var o Order
	var userID sql.NullInt64
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err = app.db.QueryRowContext(ctx, query, id).Scan(&o.ID, &userID, &o.OrderDate, &o.TotalAmount, &o.Status, &o.PaymentMethod, &o.DeliveryAddress)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			app.notFound(w)
		} else {
			app.serverError(w, err)
		}
		return
	}
	if userID.Valid {
		o.UserID = &userID.Int64
	}

	app.writeJSON(w, http.StatusOK, envelope{"order": o}, nil)
}

func (app *application) createOrder(w http.ResponseWriter, r *http.Request) {
	var input struct {
		UserID          *int64  `json:"user_id"`
		TotalAmount     float64 `json:"total_amount"`
		Status          string  `json:"status"`
		PaymentMethod   string  `json:"payment_method"`
		DeliveryAddress string  `json:"delivery_address"`
	}

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequest(w, err.Error())
		return
	}

	query := `INSERT INTO orders (user_id, total_amount, status, payment_method, delivery_address) 
              VALUES ($1, $2, $3, $4, $5) RETURNING id, order_date`
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var o Order
	err = app.db.QueryRowContext(ctx, query, input.UserID, input.TotalAmount, input.Status, input.PaymentMethod, input.DeliveryAddress).Scan(&o.ID, &o.OrderDate)
	if err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusCreated, envelope{"order": o}, nil)
}

func (app *application) updateOrderStatus(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	var input struct {
		Status string `json:"status"`
	}

	err = app.readJSON(w, r, &input)
	if err != nil {
		app.badRequest(w, err.Error())
		return
	}

	query := `UPDATE orders SET status = $1 WHERE id = $2`
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	_, err = app.db.ExecContext(ctx, query, input.Status, id)
	if err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{"message": "order status updated"}, nil)
}

func (app *application) deleteOrder(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	query := `DELETE FROM orders WHERE id = $1`
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	_, err = app.db.ExecContext(ctx, query, id)
	if err != nil {
		app.serverError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
