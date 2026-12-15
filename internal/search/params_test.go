package search

import (
	"net/url"
	"strings"
	"testing"
)

func TestSearchParams(t *testing.T) {
	cases := []struct {
		name  string
		query string
		valid bool
	}{
		{"Пустой запрос", "", true},
		{"Обычный поиск", "q=платье", true},
		{"Поиск с опечаткой", "q=патье", true},
		{"Диапазон цен", "min_price=1000&max_price=3000", true},
		{"Отрицательная цена", "min_price=-100", false},
		{"Неточная цена", "min_price=100.999", false},
		{"Неверный диапазон", "min_price=3000&max_price=1000", false},
		{"Нулевая страница", "page=0", false},
		{"Превышение лимита", "limit=101", false},
		{"Сортировка", "sort=price_asc", true},
		{"Неверная сортировка", "sort=unknown", false},
		{"Длинный запрос", "q=" + strings.Repeat("а", 201), false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			values, err := url.ParseQuery(tc.query)
			if err != nil {
				t.Fatal(err)
			}

			_, err = Parse(values)

			if (err == nil) != tc.valid {
				t.Fatalf("Ошибка проверки: %v", err)
			}
		})
	}
}

func TestSearchDefaults(t *testing.T) {
	p, err := Parse(url.Values{})

	if err != nil {
		t.Fatal(err)
	}

	if p.Page != 1 || p.Limit != 10 || p.Sort != "relevance" {
		t.Fatal("Некорректные параметры")
	}
}

func TestSearchPattern(t *testing.T) {
	if Pattern("платье") != "%платье%" {
		t.Fatal("Ошибка шаблона")
	}

	if Pattern("50%") != `%50\%%` {
		t.Fatal("Ошибка экранирования")
	}

	if Pattern("a_b") != `%a\_b%` {
		t.Fatal("Ошибка экранирования")
	}
}
