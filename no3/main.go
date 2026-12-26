package main

import (
	"errors"
	"fmt"
)

var (
	ErrNominalSalah = errors.New("nominal harus kelipatan 50000")
	ErrSaldoKurang  = errors.New("saldo tidak cukup")
)

type rekening struct {
	pemilik string
	saldo   int
}

func (r *rekening) tarik(jumlah int) error {
	if jumlah <= 0 || jumlah%50000 != 0 {
		return fmt.Errorf("gagal menarik %d: %w", jumlah, ErrNominalSalah)
	}
	if jumlah > r.saldo {
		return fmt.Errorf("gagal menarik %d: %w", jumlah, ErrSaldoKurang)
	}
	r.saldo -= jumlah
	return nil
}

func main() {
	rek := rekening{pemilik: "Rani", saldo: 300000}
	daftarTarik := []int{100000, 75000, 500000, 200000}

	for _, nominal := range daftarTarik {
		err := rek.tarik(nominal)
		if err != nil {
			if errors.Is(err, ErrNominalSalah) {
				fmt.Printf("Tarik %d ditolak, %s\n", nominal, ErrNominalSalah.Error())
			} else if errors.Is(err, ErrSaldoKurang) {
				fmt.Printf("Tarik %d ditolak, %s\n", nominal, ErrSaldoKurang.Error())
			}
			continue
		}
		fmt.Printf("Tarik %d berhasil, sisa %d\n", nominal, rek.saldo)
	}
}