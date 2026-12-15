package storage

import (
	"bytes"
	"errors"
	"image"

	_ "image/jpeg"
	_ "image/png"
)

// Проверка изображения
func ValidateImage(data []byte) (string, string, error) {
	if len(data) == 0 || int64(len(data)) > MaxImageSize {
		return "", "", errors.New("Размер файла: до 10 МиБ")
	}

	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", "", errors.New("Допустимы JPG и PNG")
	}

	if cfg.Width < 1 || cfg.Height < 1 ||
		int64(cfg.Width)*int64(cfg.Height) > 16000000 {

		return "", "", errors.New("Недопустимое разрешение")
	}

	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		return "", "", errors.New("Повреждённое изображение")
	}

	switch format {
	case "jpeg":
		return "image/jpeg", ".jpg", nil
	case "png":
		return "image/png", ".png", nil
	default:
		return "", "", errors.New("Недопустимый формат")
	}
}
