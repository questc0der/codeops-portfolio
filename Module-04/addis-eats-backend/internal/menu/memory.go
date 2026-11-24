package menu

type MemoryStore struct {
	dishes []Dish
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		dishes: []Dish{
			{ID: "doro-wot", Name: "Doro Wot", PriceSantim: 25000, IsFasting: false},
			{ID: "tibs", Name: "Tibs", PriceSantim: 20000, IsFasting: false},
			{ID: "kitfo", Name: "Kitfo", PriceSantim: 30000, IsFasting: false},
			{ID: "shiro", Name: "Shiro", PriceSantim: 10000, IsFasting: true},
			{ID: "misir-wot", Name: "Misir Wot", PriceSantim: 12000, IsFasting: true},
			{ID: "gomen", Name: "Gomen", PriceSantim: 8000, IsFasting: true},
			{ID: "firfir", Name: "Firfir", PriceSantim: 15000, IsFasting: true},
			{ID: "beyaynet", Name: "Beyaynet", PriceSantim: 18000, IsFasting: true},
		},
	}
}

func (m *MemoryStore) All() ([]Dish, error) {
	return m.dishes, nil
}

func (m *MemoryStore) ByID(id string) (Dish, error) {
	for _, dish := range m.dishes {
		if dish.ID == id {
			return dish, nil
		}
	}

	return Dish{}, ErrNotFound
}
