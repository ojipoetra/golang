package fungsi

import (
	"strings"
)

func Calculation(number ...int) float64 {
	// Fungsi variadic adalah fungsi yang dapat menerima jumlah argumen yang tidak terbatas
	// Fungsi ini akan mengembalikan hasil penjumlahan dari semua argumen yang diberikan
	// Fungsi ini juga dapat menerima argumen dengan tipe data yang sama

	total := 0
	for _, value := range number {
		// total += value
		total = total + value
	}

	// var argumen = float64(total) / float64(len(number))
	var argumen = float64(total) / float64(len(number))
	return argumen
}

func Hobies(name string, hobies ...string) {
	var hobbiesAsString = strings.Join(hobies, ", ")
	// fmt.Printf("Hello, my name is, %s \n", name)
	println("Hello, my name is,", name)
	println("My Hobies : ", hobbiesAsString)
}
