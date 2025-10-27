package array

var furniture = [4]string{"sofa", "table", "chair", "bad"} // array dengan panjang element 4

/*
Inisialisasi Nilai Awal Array Tanpa Jumlah Elemen
Deklarasi array yang nilainya diset di awal, boleh tidak dituliskan jumlah lebar array-nya,
cukup ganti dengan tanda 3 titik (...). Metode penulisan ini membuat kapasitas array otomatis
dihitung dari jumlah elemen array yang ditulis.
*/
var electronics = [...]string{"TV", "AC", "Laptop", "Handphone"} // array tanpa panjang element

func Furniture() {
	for i := 0; i < len(furniture); i++ {
		println("Furniture ke - ", i, " = ", furniture[i])
	}
}

func Electronic() {

	// for i := 0; i < len(electronics); i++ {
	// 	println("Electronics ke - ", i, " = ", electronics[i])
	// }

	/*
	   Perulangan Elemen Array Menggunakan Keyword for - range
	   Ada cara lain yang lebih sederhana untuk operasi perulangan array,
	   yaitu menggunakan kombinasi keyword for - range
	*/

	// for i, fruit := range electronics {
	// 	println("Electronics ke - ", i, " = ", fruit)
	// }

	/*
		Penggunaan Variabel Underscore _ Dalam for - range
		Terkadang, dalam penerapan looping menggunakan for - range, ada kebutuhan di mana
		yang dibutuhkan dari perulangan adlah adalah elemen-nya saja, sedangkan indeks-nya
		Di sinilah salah satu kegunaan dari variabel pengangguran, atau underscore (_). Tampung
		saja nilai yang tidak ingin digunakan ke underscore.
	*/
	for _, fruit := range electronics {
		println("Electronics = ", fruit)
	}
}