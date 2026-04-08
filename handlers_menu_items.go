package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"
)

func (app *application) listMenuItems(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id, category_id, name, description, price, is_available, created_at FROM menu_items ORDER BY id`
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var items []MenuItem
	for rows.Next() {
		var mi MenuItem
		var categoryID sql.NullInt64
		err := rows.Scan(&mi.ID, &categoryID, &mi.Name, &mi.Description, &mi.Price, &mi.IsAvailable, &mi.CreatedAt)
		if err != nil {
			app.serverError(w, err)
			return
		}
		if categoryID.Valid {
			mi.CategoryID = &categoryID.Int64
		}
		items = append(items, mi)
	}

	app.writeJSON(w, http.StatusOK, envelope{"menu_items": items}, nil)
}

func (app *application) getMenuItem(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	query := `SELECT id, category_id, name, description, price, is_available, created_at FROM menu_items WHERE id = $1`
	var mi MenuItem
	var categoryID sql.NullInt64
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err = app.db.QueryRowContext(ctx, query, id).Scan(&mi.ID, &categoryID, &mi.Name, &mi.Description, &mi.Price, &mi.IsAvailable, &mi.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			app.notFound(w)
		} else {
			app.serverError(w, err)
		}
		return
	}
	if categoryID.Valid {
		mi.CategoryID = &categoryID.Int64
	}

	app.writeJSON(w, http.StatusOK, envelope{"menu_item": mi}, nil)
}

func (app *application) createMenuItem(w http.ResponseWriter, r *http.Request) {
	var input struct {
		CategoryID  *int64  `json:"category_id"`
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Price       float64 `json:"price"`
		IsAvailable bool    `json:"is_available"`
	}

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequest(w, err.Error())
		return
	}

	v := newValidator()
	v.Check(input.Name != "", "name", "must be provided")
	v.Check(len(input.Name) <= 100, "name", "must not exceed 100 characters")
	v.Check(input.Price >= 0, "price", "must be non-negative")

	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	query := `INSERT INTO menu_items (category_id, name, description, price, is_available) VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at`
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var categoryID interface{} = nil
	if input.CategoryID != nil {
		categoryID = *input.CategoryID
	}

	var mi MenuItem
	mi.Name = input.Name
	mi.Description = input.Description
	mi.Price = input.Price
	mi.IsAvailable = input.IsAvailable
	mi.CategoryID = input.CategoryID

	err = app.db.QueryRowContext(ctx, query, categoryID, mi.Name, mi.Description, mi.Price, mi.IsAvailable).Scan(&mi.ID, &mi.CreatedAt)
	if err != nil {
		app.serverError(w, err)
		return
	}

	headers := http.Header{"Location": []string{fmt.Sprintf("/menu-items/%d", mi.ID)}}
	app.writeJSON(w, http.StatusCreated, envelope{"menu_item": mi}, headers)
}

func (app *application) updateMenuItem(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	var input struct {
		CategoryID  *int64  `json:"category_id"`
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Price       float64 `json:"price"`
		IsAvailable bool    `json:"is_available"`
	}

	err = app.readJSON(w, r, &input)
	if err != nil {
		app.badRequest(w, err.Error())
		return
	}

	query := `UPDATE menu_items SET category_id = $1, name = $2, description = $3, price = $4, is_available = $5 WHERE id = $6 RETURNING id`
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var categoryID interface{} = nil
	if input.CategoryID != nil {
		categoryID = *input.CategoryID
	}

	var returnedID int64
	err = app.db.QueryRowContext(ctx, query, categoryID, input.Name, input.Description, input.Price, input.IsAvailable, id).Scan(&returnedID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			app.notFound(w)
		} else {
			app.serverError(w, err)
		}
		return
	}

	mi := MenuItem{ID: id, CategoryID: input.CategoryID, Name: input.Name, Description: input.Description, Price: input.Price, IsAvailable: input.IsAvailable}
	app.writeJSON(w, http.StatusOK, envelope{"menu_item": mi}, nil)
}

func (app *application) deleteMenuItem(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	query := `DELETE FROM menu_items WHERE id = $1`
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	result, err := app.db.ExecContext(ctx, query, id)
	if err != nil {
		app.serverError(w, err)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		app.serverError(w, err)
		return
	}
	if rowsAffected == 0 {
		app.notFound(w)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
