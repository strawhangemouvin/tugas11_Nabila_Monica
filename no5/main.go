package main

import "fmt"

func jalankanAman(nama string, tugas func()) (berhasil bool) {
	berhasil = true
	defer func() {
		if r := recover(); r != nil {
			berhasil = false
			fmt.Printf("%s gagal (%v)\n", nama, r)
		}
	}()

	tugas()
	fmt.Printf("%s berhasil\n", nama)
	return berhasil
}

func main() {
	nilai := []int{70, 80, 90}
	nol := 0
	jumlah := 0
	sukses := 0

	if jalankanAman("Cetak nilai", func() {
		fmt.Println("  nilai:", nilai)
	}) {
		sukses++
	}

	if jalankanAman("Ambil nilai ke-5:", func() {
		_ = nilai[4]
	}) {
		sukses++
	}

	if jalankanAman("Rata-rata per kelompok", func() {
		_ = 240 / nol
	}) {
		sukses++
	}

	if jalankanAman("Jumlah nilai", func() {
		for _, n := range nilai {
			jumlah += n
		}
		fmt.Println("  jumlah:", jumlah)
	}) {
		sukses++
	}

	fmt.Printf("Selesai: %d dari 4 tugas berhasil\n", sukses)
}