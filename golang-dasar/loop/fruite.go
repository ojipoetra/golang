package loop

import "fmt"

var fruits = []string{"apple", "banana", "strowberry", "orange"}

func Fruits() {

	for i := 0; i < 5; i++{
		fmt.Println("Angka ke - ", i)
	} 

	for i := 0; i < len((fruits)); i++ {
		println(fruits[i])
	}

	
	/*
	Penggunaan Keyword for Dengan Argumen Hanya Kondisi
	Cara ke-2 adalah dengan menuliskan kondisi setelah keyword for (hanya kondisi).
	Deklarasi dan iterasi variabel counter tidak dituliskan setelah keyword, hanya kondisi perulangan saja.
	Konsepnya mirip seperti while milik bahasa pemrograman lain.
	*/
	
	// var i = 0
	// for i < len(fruits) {
	// 	println(fruits[i])
	// 	i++
	// }

	for  i := 0; i < len(fruits);  {
		println("Fruit = ", fruits[i])
		i++
	}

/*
Penggunaan Keyword break & continue
Keyword break digunakan untuk menghentikan secara paksa sebuah perulangan,
sedangkan continue dipakai untuk memaksa maju ke perulangan berikutnya.
*/

	for i :=  0; i < len(fruits); i++ {
		if fruits[i] == "banana"{
			continue // jika ketemu banana, lanjut ke perulangan berikutnya
		}

		if fruits[i] == "orange" {
			break // jika ketemu strowberry, hentikan perulangan
		}

		println("Eatting fruit =", fruits[i])
	}

}