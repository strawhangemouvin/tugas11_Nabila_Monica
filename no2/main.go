package main

import (
	"fmt"
	"strconv"
)

func ubahNilai(teks string) (int, error) {
	nilai, err := strconv.Atoi(teks)
	if err != nil {
		return 0, fmt.Errorf("%q bukan angka", teks)
	}
	if nilai < 0 || nilai > 100 {
		return 0, fmt.Errorf("%d di luar rentang 0-100", nilai)
	}
	return nilai, nil
}

func main() {
	masukan := []string{"80", "9O", "75", "", "120", "65"}

	total := 0
	jumlahValid := 0

	for _, item := range masukan {
		nilai, err := ubahNilai(item)
		if err != nil {
			fmt.Println("Lewati:", err)
			continue
		}
		total += nilai
		jumlahValid++
	}

	rataRata := float64(total) / float64(jumlahValid)

	fmt.Println("Nilai valid:", jumlahValid)
	fmt.Printf("Rata-rata : %.2f\n", rataRata)
}