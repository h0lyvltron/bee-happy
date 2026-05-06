package web

import (
	"strings"

	"bee-happy/server/internal/domain"
)

func FilterCheckinOrders(orders []domain.Order, day, search string) []domain.Order {
	q := strings.TrimSpace(search)
	if q != "" {
		ql := strings.ToLower(q)
		var out []domain.Order
		for _, o := range orders {
			if strings.Contains(strings.ToLower(o.Name), ql) || strings.Contains(strings.ToLower(o.Phone), ql) {
				out = append(out, o)
			}
		}
		return out
	}
	var out []domain.Order
	for _, o := range orders {
		if o.Day == day {
			out = append(out, o)
		}
	}
	return out
}

func InventoryRows(orders []domain.Order, inv map[string]int, day, filter string) []domain.Stats {
	var all []domain.Stats
	for _, size := range domain.Sizes {
		for _, breed := range domain.Breeds {
			for _, queen := range domain.Queens {
				st := domain.GetStats(orders, inv, "Package", size, breed, queen, day)
				all = append(all, st)
			}
		}
	}
	for _, breed := range domain.Breeds {
		for _, queen := range domain.Queens {
			st := domain.GetStats(orders, inv, "Nuc", "N/A", breed, queen, day)
			all = append(all, st)
		}
	}
	switch filter {
	case "Packages":
		var f []domain.Stats
		for _, r := range all {
			if r.Type == "Package" {
				f = append(f, r)
			}
		}
		return f
	case "Nucs":
		var f []domain.Stats
		for _, r := range all {
			if r.Type == "Nuc" {
				f = append(f, r)
			}
		}
		return f
	default:
		return all
	}
}

func ShortfallCount(rows []domain.Stats) int {
	n := 0
	for _, r := range rows {
		if r.Net < 0 {
			n++
		}
	}
	return n
}

func FindOrder(orders []domain.Order, id string) *domain.Order {
	for i := range orders {
		if orders[i].ID == id {
			return &orders[i]
		}
	}
	return nil
}
