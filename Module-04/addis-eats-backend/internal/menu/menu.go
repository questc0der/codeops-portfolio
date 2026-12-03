package menu

import (
	"errors"
)

var ErrNotFound = errors.New("Dish not Found")

var SortFields = []string{"name", "-name", "price", "-price"}

type DishReader interface {
	All() ([]Dish, error)
	ByID(string) (Dish, error)
	ETag(q Query) string
	Page(q Query, page, limit int) ([]Dish, int, error)
}

type Dish struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	PriceSantim int    `json:"price_santim"`
	IsFasting   bool   `json:"is_fasting"`
	Note        string `json:"note,omitempty"`
	internal    string
}

type Query struct {
	Fasting *bool
	Sort    string
}
