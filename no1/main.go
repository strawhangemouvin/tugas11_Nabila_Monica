package main

import (
	"errors"
	"fmt"
)

func bagi(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("tidak bisa membagi dengan nol")
	}
	return a / b, nil
}

func main() {
	pasangan := [][2]float64{
		{10, 4},
		{7, 0},
		{9, 3},
	}

	for _, p := range pasangan {
		a, b := p[0], p[1]
		hasil, err := bagi(a, b)
		if err != nil {
			fmt.Printf("%.0f / %.0f = error: %s\n", a, b, err.Error())
			continue
		}
		fmt.Printf("%.0f / %.0f = %.2f\n", a, b, hasil)
	}
}