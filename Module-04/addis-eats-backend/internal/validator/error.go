package validator

import (
	"fmt"
)

type Error struct {
	Fields map[string]string
}

func (e *Error) Error() string {
	return fmt.Sprintf("validation failed on %d field(s)",
		len(e.Fields))
}

// func New(area string, items []Dish) (Order, error) {
// 	if len(items) == 0 {
// 		return Order{}, &validator.Error{Fields: map[string]string{
// 			"dish_ids": "must not be empty"}}
// 	}
// }
