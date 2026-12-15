package search

import (
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Params struct {
	Query    string
	Category string
	MinPrice string
	MaxPrice string
	Sort     string
	Page     int
	Limit    int
}

var pricePattern = regexp.MustCompile(
	`^[0-9]{1,10}(\.[0-9]{1,2})?$`,
)

// Цена в копейках
func priceCents(value string) (int64, error) {
	if !pricePattern.MatchString(value) {
		return 0, errors.New("Некорректная цена")
	}

	parts := strings.SplitN(value, ".", 2)
	whole, _ := strconv.ParseInt(parts[0], 10, 64)

	fraction := "00"
	if len(parts) == 2 {
		fraction = (parts[1] + "00")[:2]
	}

	cents, _ := strconv.ParseInt(fraction, 10, 64)

	return whole*100 + cents, nil
}

// Проверка параметров
func Parse(values url.Values) (Params, error) {
	p := Params{
		Query:    strings.TrimSpace(values.Get("q")),
		Category: strings.TrimSpace(values.Get("category")),
		MinPrice: strings.TrimSpace(values.Get("min_price")),
		MaxPrice: strings.TrimSpace(values.Get("max_price")),
		Sort:     strings.TrimSpace(values.Get("sort")),
		Page:     1,
		Limit:    10,
	}

	if utf8.RuneCountInString(p.Query) > 200 {
		return p, errors.New("Запрос: до 200 символов")
	}

	if utf8.RuneCountInString(p.Category) > 80 {
		return p, errors.New("Категория: до 80 символов")
	}

	var min, max int64
	var err error

	if p.MinPrice != "" {
		min, err = priceCents(p.MinPrice)
		if err != nil {
			return p, err
		}
	}

	if p.MaxPrice != "" {
		max, err = priceCents(p.MaxPrice)
		if err != nil {
			return p, err
		}
	}

	if p.MinPrice != "" && p.MaxPrice != "" && min > max {
		return p, errors.New("Некорректный диапазон цен")
	}

	if value := values.Get("page"); value != "" {
		p.Page, err = strconv.Atoi(value)

		if err != nil || p.Page < 1 || p.Page > 1000000 {
			return p, errors.New("Некорректная страница")
		}
	}

	if value := values.Get("limit"); value != "" {
		p.Limit, err = strconv.Atoi(value)

		if err != nil || p.Limit < 1 || p.Limit > 100 {
			return p, errors.New("Лимит: 1–100")
		}
	}

	if p.Sort == "" {
		p.Sort = "relevance"
	}

	switch p.Sort {
	case "relevance", "price_asc", "price_desc", "newest":
	default:
		return p, errors.New("Некорректная сортировка")
	}

	return p, nil
}

// Экранирование шаблона поиска
func Pattern(value string) string {
	replacer := strings.NewReplacer(
		`\`, `\\`,
		`%`, `\%`,
		`_`, `\_`,
	)

	return "%" + replacer.Replace(value) + "%"
}
