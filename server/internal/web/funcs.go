package web

import (
	"html/template"
	"net/url"

	"bee-happy/server/internal/domain"
)

var tmplFuncs = template.FuncMap{
	"qesc":   url.QueryEscape,
	"days":   func() []string { return domain.Days },
	"breeds": func() []string { return domain.Breeds },
	"queens": func() []string { return domain.Queens },
	"sizes":  func() []string { return domain.Sizes },
	"mod":  func(i, m int) int { return i % m },
	"pkey": domain.PKey,
	"list": func(items ...string) []string { return items },
	"rev": func(orders []domain.Order) []domain.Order {
		if len(orders) == 0 {
			return orders
		}
		o := append([]domain.Order(nil), orders...)
		for i, j := 0, len(o)-1; i < j; i, j = i+1, j-1 {
			o[i], o[j] = o[j], o[i]
		}
		return o
	},
}
