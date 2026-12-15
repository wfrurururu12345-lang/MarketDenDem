package storage

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"testing"
)

func TestImageValidation(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))

	var jpgData, pngData bytes.Buffer

	if err := jpeg.Encode(&jpgData, img, nil); err != nil {
		t.Fatal(err)
	}

	if err := png.Encode(&pngData, img); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name  string
		data  []byte
		mime  string
		ext   string
		valid bool
	}{
		{"Корректный JPG", jpgData.Bytes(), "image/jpeg", ".jpg", true},
		{"Корректный PNG", pngData.Bytes(), "image/png", ".png", true},
		{"Пустой файл", nil, "", "", false},
		{"Поддельное изображение", []byte("Не фотография"), "", "", false},
		{"Повреждённый файл", jpgData.Bytes()[:10], "", "", false},
		{"Превышение размера", make([]byte, MaxImageSize+1), "", "", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mime, ext, err := ValidateImage(tc.data)

			if (err == nil) != tc.valid {
				t.Fatalf("Ошибка проверки: %v", err)
			}

			if tc.valid && (mime != tc.mime || ext != tc.ext) {
				t.Fatal("Некорректный формат")
			}
		})
	}
}
