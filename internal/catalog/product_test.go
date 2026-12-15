package catalog

import (
	"encoding/json"
	"testing"
)

func TestProductValidation(t *testing.T) {
	cases := []struct {
		name   string
		change func(*ProductInput)
		valid  bool
	}{
		{
			"Корректный товар",
			func(p *ProductInput) {},
			true,
		},
		{
			"Пустое название",
			func(p *ProductInput) { p.Title = "" },
			false,
		},
		{
			"Отрицательная цена",
			func(p *ProductInput) { p.Price = "-100" },
			false,
		},
		{
			"Пустое описание",
			func(p *ProductInput) { p.Description = "" },
			false,
		},
		{
			"Пустая категория",
			func(p *ProductInput) { p.Category = "" },
			false,
		},
		{
			"Неточная цена",
			func(p *ProductInput) { p.Price = "100.999" },
			false,
		},
		{
			"Превышение цены",
			func(p *ProductInput) { p.Price = "10000000000" },
			false,
		},
		{
			"Цена отсутствует",
			func(p *ProductInput) { p.Price = "" },
			false,
		},
		{
			"Нулевая цена",
			func(p *ProductInput) { p.Price = "0" },
			true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			product := ProductInput{
				Title:       "Наушники",
				Description: "Беспроводные наушники",
				Price:       json.Number("2999.90"),
				Category:    "Электроника",
			}

			tc.change(&product)

			err := product.Validate()

			if (err == nil) != tc.valid {
				t.Errorf(
					"Ожидалось: %v, ошибка: %v",
					tc.valid, err,
				)
			}
		})
	}
}

func TestProductID(t *testing.T) {
	if !ValidID("a19e79c2-70de-4e8e-a83f-3e09a610721d") {
		t.Fatal("Корректный UUID отклонён")
	}

	if ValidID("invalid-id") {
		t.Fatal("Некорректный UUID принят")
	}
}

func TestProductNormalization(t *testing.T) {
	product := ProductInput{
		Title:       "  Наушники  ",
		Description: "  Беспроводные наушники  ",
		Price:       json.Number("100.50"),
		Category:    "  Электроника  ",
	}

	if err := product.Validate(); err != nil {
		t.Fatal(err)
	}

	if product.Title != "Наушники" ||
		product.Description != "Беспроводные наушники" ||
		product.Category != "Электроника" {

		t.Fatal("Лишние пробелы не удалены")
	}
}
