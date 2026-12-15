package auth

import "testing"

func TestPasswordVerification(t *testing.T) {
	password := "MarketDenDem2026!"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		password string
		hash     string
		want     bool
	}{
		{
			"correct_password",
			password,
			hash,
			true,
		},
		{
			"wrong_password",
			"WrongPassword2026!",
			hash,
			false,
		},
		{
			"empty_password",
			"",
			hash,
			false,
		},
		{
			"damaged_hash",
			password,
			"invalid_hash",
			false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := VerifyPassword(tc.password, tc.hash)

			if got != tc.want {
				t.Errorf(
					"expected %v, got %v",
					tc.want,
					got,
				)
			}
		})
	}
}

func TestUniqueSalt(t *testing.T) {
	password := "MarketDenDem2026!"

	firstHash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	secondHash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	if firstHash == secondHash {
		t.Fatal("identical passwords produced identical hashes")
	}
}

func TestShortPassword(t *testing.T) {
	_, err := HashPassword("123")

	if err == nil {
		t.Fatal("short password must be rejected")
	}
}
