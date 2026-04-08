package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"
)

func (app *application) listCategories(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id, name, description FROM categories ORDER BY id`
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var categories []Category
	for rows.Next() {
		var c Category
		err := rows.Scan(&c.ID, &c.Name, &c.Description)
		if err != nil {
			app.serverError(w, err)
			return
		}
		categories = append(categories, c)
	}

	app.writeJSON(w, http.StatusOK, envelope{"categories": categories}, nil)
}

func (app *application) getCategory(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	query := `SELECT id, name, description FROM categories WHERE id = $1`
	var c Category
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err = app.db.QueryRowContext(ctx, query, id).Scan(&c.ID, &c.Name, &c.Description)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			app.notFound(w)
		} else {
			app.serverError(w, err)
		}
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{"category": c}, nil)
}

func (app *application) createCategory(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequest(w, err.Error())
		return
	}

	v := newValidator()
	v.Check(input.Name != "", "name", "must be provided")
	v.Check(len(input.Name) <= 50, "name", "must not exceed 50 characters")

	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	query := `INSERT INTO categories (name, description) VALUES ($1, $2) RETURNING id`
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var category Category
	category.Name = input.Name
	category.Description = input.Description

	err = app.db.QueryRowContext(ctx, query, category.Name, category.Description).Scan(&category.ID)
	if err != nil {
		app.serverError(w, err)
		return
	}

	headers := http.Header{"Location": []string{fmt.Sprintf("/categories/%d", category.ID)}}
	app.writeJSON(w, http.StatusCreated, envelope{"category": category}, headers)
}

func (app *application) updateCategory(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	var input struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	err = app.readJSON(w, r, &input)
	if err != nil {
		app.badRequest(w, err.Error())
		return
	}

	query := `UPDATE categories SET name = $1, description = $2 WHERE id = $3 RETURNING id`
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var returnedID int64
	err = app.db.QueryRowContext(ctx, query, input.Name, input.Description, id).Scan(&returnedID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			app.notFound(w)
		} else {
			app.serverError(w, err)
		}
		return
	}

	category := Category{ID: id, Name: input.Name, Description: input.Description}
	app.writeJSON(w, http.StatusOK, envelope{"category": category}, nil)
}

func (app *application) deleteCategory(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	query := `DELETE FROM categories WHERE id = $1`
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
