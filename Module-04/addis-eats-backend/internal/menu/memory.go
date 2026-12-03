package menu

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
	"sync"
)

//2. Write memory.go holding the eight dishes and satisfying DishReader. Do not mention the
//interface in the file.

type DishStore struct {
	mu     sync.RWMutex
	dishes []Dish
}

func NewMemoryStore() DishReader {
	return &DishStore{
		dishes: []Dish{
			{ID: "1", Name: "Injera basket", PriceSantim: 4500, IsFasting: true},
			{ID: "2", Name: "Shiro", PriceSantim: 12000, IsFasting: true},
			{ID: "3", Name: "Beyaynetu", PriceSantim: 15000, IsFasting: true},
			{ID: "4", Name: "Misir Wat", PriceSantim: 11000, IsFasting: true},
			{ID: "5", Name: "Tibs", PriceSantim: 24000, IsFasting: false},
			{ID: "6", Name: "Doro Wat", PriceSantim: 18500, IsFasting: false},
			{ID: "7", Name: "Kitfo", PriceSantim: 26000, IsFasting: false},
			{ID: "8", Name: "Firfir", PriceSantim: 13500, IsFasting: false}},
	}

}

func (d DishStore) All() ([]Dish, error) {
	return d.dishes, nil
}
func (d DishStore) ByID(id string) (Dish, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	for _, v := range d.dishes {
		if v.ID == id {
			return v, nil
		}
	}
	return Dish{}, ErrNotFound
}

func (d *DishStore) Page(q Query, page, limit int) ([]Dish, int, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var filtered []Dish
	for _, s := range d.dishes {
		if q.Fasting != nil && s.IsFasting != *q.Fasting {
			continue
		}
		filtered = append(filtered, s)
	}
	total := len(filtered)

	sort.Slice(filtered, func(i, j int) bool {
		switch q.Sort {
		case "-name":
			return strings.Compare(filtered[i].Name, filtered[j].Name) > 0
		case "price":
			return filtered[i].PriceSantim < filtered[j].PriceSantim
		case "-price":
			return filtered[i].PriceSantim > filtered[j].PriceSantim
		case "name":
			fallthrough
		default:
			return strings.Compare(filtered[i].Name, filtered[j].Name) < 0
		}
	})

	// 3. Perform Bounded Slice Calculation (Offset Pagination) [12]
	offset := (page - 1) * limit
	if offset >= total {
		// Return empty non-nil slice so JSON encodes as `[]` instead of `null`
		return []Dish{}, total, nil
	}

	end := min(offset+limit, total)

	result := make([]Dish, end-offset)
	copy(result, filtered[offset:end])
	return result, total, nil
}

func (s *DishStore) ETag(q Query) string {
	dishes, total, _ := s.Page(q, 1, 1000)

	h := sha256.New()
	fmt.Fprintf(h, "%d-%d", total, len(dishes))
	for _, d := range dishes {
		fmt.Fprintf(h, "%s:%d;", d.ID, d.PriceSantim)
	}

	return fmt.Sprintf(`W/"%x"`, h.Sum(nil)[:8])
}
