package fungsi

import "fmt"

func DividerNumber(m, n int) {
	if n == 0 {
		fmt.Printf("Pembagian %d / %d tidak dapat dilakukan\n", m, n)
		return
	}
	var result = m / n
	fmt.Printf("Hasil pembagian %d / %d = %d\n", m, n, result)
}

func Calculate(diameter float64) (float64, float64) {
	const phi = 3.14
	var cirumference = phi * diameter
	var area = phi * (diameter / 2) * (diameter / 2)
	return cirumference, area
}
