package catalog

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

type Product struct {
	ID          string      `json:"id"`
	SellerID    string      `json:"seller_id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Price       json.Number `json:"price"`
	Category    string      `json:"category"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	Images      []string    `json:"images"`
}

type ProductInput struct {
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Price       json.Number `json:"price"`
	Category    string      `json:"category"`
}

var pricePattern = regexp.MustCompile(
	`^[0-9]{1,10}(\.[0-9]{1,2})?$`,
)

var uuidPattern = regexp.MustCompile(
	`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`,
)

func ValidID(id string) bool {
	return uuidPattern.MatchString(id)
}

func (p *ProductInput) Validate() error {
	p.Title = strings.TrimSpace(p.Title)
	p.Description = strings.TrimSpace(p.Description)
	p.Category = strings.TrimSpace(p.Category)

	titleLength := utf8.RuneCountInString(p.Title)
	descriptionLength := utf8.RuneCountInString(p.Description)
	categoryLength := utf8.RuneCountInString(p.Category)

	if titleLength < 2 || titleLength > 150 {
		return errors.New(
			"Название: 2–150 символов",
		)
	}

	if descriptionLength < 1 || descriptionLength > 5000 {
		return errors.New(
			"Описание: 1–5000 символов",
		)
	}

	if !pricePattern.MatchString(p.Price.String()) {
		return errors.New(
			"Некорректная цена",
		)
	}

	if categoryLength < 2 || categoryLength > 80 {
		return errors.New(
			"Категория: 2–80 символов",
		)
	}

	return nil
}
