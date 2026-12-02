package main

import (
	"errors"
	"math"
	"net/http"

	"example.com/m/internal/menu"
)

type envelope map[string]any

func (app *application) listDishes(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()

	page, err := readInt(qs, "page", 1)
	if err != nil || page < 1 {
		app.badRequest(w, "page must be a positive integer")
		return
	}

	limit, err := readInt(qs, "limit", 20)
	if err != nil || limit < 1 {
		app.badRequest(w, "limit must be a positive integer")
		return
	}
	limit = min(limit, 100)

	fastingVal, fastingOk := readBool(qs, "fasting")
	if qs.Has("fasting") && !fastingOk {
		app.badRequest(w, "fasting must be true or false")
		return
	}

	sortVal, sortOk := readSort(qs, menu.SortFields, "name")
	if !sortOk {
		app.badRequest(w, "unknown sort: "+sortVal)
		return
	}

	q := menu.Query{Sort: sortVal}
	if qs.Has("fasting") {
		q.Fasting = &fastingVal
	}

	etag := app.dishes.ETag(q)
	w.Header().Set("Cache-Control", "public, max-age=60")
	w.Header().Set("ETag", etag)

	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	dishes, total, err := app.dishes.Page(q, page, limit)
	if err != nil {
		// app.handleError(w, r, err)
		return
	}

	pages := int(math.Ceil(float64(total) / float64(limit)))
	if pages == 0 {
		pages = 1
	}

	filtersMeta := map[string]any{}
	if q.Fasting != nil {
		filtersMeta["fasting"] = *q.Fasting
	}

	writeJSON(w, http.StatusOK, envelope{
		"data": dishes,
		"meta": map[string]any{
			"page":    page,
			"limit":   limit,
			"total":   total,
			"pages":   pages,
			"sort":    sortVal,
			"filters": filtersMeta,
		},
	})
}

func (app *application) getDish(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	dish, err := app.dishes.ByID(id)
	if err != nil {
		if errors.Is(err, menu.ErrNotFound) {
			writeError(w, http.StatusNotFound, envelope{"message": menu.ErrNotFound.Error()})
			return
		}
		writeError(w, http.StatusInternalServerError, "Unexpected error occurred")
	}
	w.Header().Set("Cache-Control", "public, max-age=60")
	writeJSON(w, http.StatusOK, envelope{"data": dish})
}
