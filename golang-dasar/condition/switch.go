package condition

import "fmt"

/*
Pemanfaatan case Untuk Banyak Kondisi
Sebuah case dapat menampung banyak kondisi. Cara penerapannya yaitu dengan menuliskan
nilai pembanding-pembanding variabel yang di-switch setelah keyword case dipisah tanda koma (,).
*/

var Nilai = 80

func NilaiUjian() {
	switch Nilai {
	case 75:
		println("Kamu mendapatkan nilai C")

	case 60:
		println("Kamu mendapatkan nilai D")
	case 78,80,81://pembanding dengan tanda koma (,)
		println("Kamu mendapatkan nilai B")
	case 84:
		println("Kamu mendapatkan nilai A")
	default:
		println("Kamu mendapatkan nilai E")
	}
}

/*
Kurung Kurawal Pada Keyword case & default
Tanda kurung kurawal ({ }) bisa diterapkan pada keyword case dan default.
Tanda ini opsional, boleh dipakai boleh tidak. Bagus jika dipakai pada blok kondisi
 yang di dalamnya ada banyak statement, dengannya kode akan terlihat lebih rapi.
*/

var point = 6

func NilaiKompetensi() {

	switch point {
	case 8:
		println("perfect")
	case 7, 5, 4:
		println("awesome")
	default:
		{ // menggunakan kurung kurawal
			println("not bad")
			println("you can be better!")
		}
	}
}

/*
Switch Dengan Gaya if - else
Uniknya di Go, switch bisa digunakan dengan gaya ala if-else.
Nilai yang akan dibandingkan tidak dituliskan setelah keyword switch, 
melainkan akan ditulis langsung dalam bentuk perbandingan dalam keyword case.
*/

var Potongan = 0.5 // potongan sebesar 50%
var Belanja = 200.0 //harga belanja


func Diskon()  {
	switch {
		case Belanja >= 200.0 : // perbandingan tanpa variabel
			total := Belanja - (Belanja * Potongan)
			fmt.Printf("Selamat! Anda dapat diskon 50%%. Total bayar: %.2f\n", total)
		default:
			println("Tidak ada diskon untuk belanja di bawah 200.0")
	}
}