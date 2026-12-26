package main

import (
	"errors"
	"fmt"
	"strings"
)

type ErrValidasi struct {
	Field string
	Pesan string
}

func (e *ErrValidasi) Error() string {
	return fmt.Sprintf("field %s %s", e.Field, e.Pesan)
}

func validasi(username, email string, umur int) error {
	if len(username) < 4 {
		return &ErrValidasi{
			Field: "username",
			Pesan: "minimal 4 karakter",
		}
	}
	if !strings.Contains(email, "@") {
		return &ErrValidasi{
			Field: "email",
			Pesan: "harus mengandung @",
		}
	}
	if umur < 17 {
		return &ErrValidasi{
			Field: "umur",
			Pesan: "minimal 17 tahun",
		}
	}
	return nil
}

type pendaftar struct {
	username string
	email    string
	umur     int
}

func main() {
	daftar := []pendaftar{
		{"rina", "rina@mail.com", 20},
		{"bo", "bo@mail.com", 22},
		{"dimas", "dimas.mail.com", 19},
		{"sari", "sari@mail.com", 15},
	}

	for _, p := range daftar {
		err := validasi(p.username, p.email, p.umur)
		if err != nil {
			var vErr *ErrValidasi
			if errors.As(err, &vErr) {
				fmt.Printf("%s : ditolak (%s)\n", p.username, vErr.Error())
			}
			continue
		}
		fmt.Printf("%s : diterima\n", p.username)
	}
}