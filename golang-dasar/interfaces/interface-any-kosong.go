package interfaces

import (
	"fmt"
)

/*
Any / interface{} / Interface Kosong
Interface kosong atau empty interface yang dinotasikan dengan interface{} atau any,
merupakan tipe data yang sangat spesial karena variabel bertipe ini bisa menampung segala
jenis data, baik itu numerik, string, bahkan array, pointer, apapun.
*/

//Contoh sederhana dari interface kosong

var data interface{} // mendeklarasikan variabel data bertipe interface kosong

func GetData() {
	data = 12 // type data int / numerik
	fmt.Println("Angka: ", data)

	data = "Hello word" //type data string
	fmt.Println("String: ", data)

	data = []int{1, 2, 3, 4, 5} // type data array / slice
	fmt.Println("Array: ", data)
}

/*
Kombinasi Slice, map, dan interface{}
Tipe []map[string]interface{} adalah salah satu tipe yang paling sering digunakan
untuk menyimpan sekumpulan data berbasis key-value.
Tipe tersebut merupakan alternatif dari slice struct.
*/

func Students() {
	var data map[string]interface{} // mendeklarasikan variabel data bertipe map[string]interface{}

	data = map[string]interface{}{
		"name":  "Fahruroji",
		"hobby": []string{"Reading", "Coding", "Gaming"},
		"age":   29,
	}

	for _, values := range data {
		switch values.(type) { // menggunakan type assertion
		case string:
			fmt.Println("Name: ", values)
		case []string:
			fmt.Println("Hobies: ", values)
		case int:
			fmt.Println("Age: ", values)
		default:
			fmt.Println("Unknown type")
		}
	}
}

/*
Casting Variabel Interface Kosong Ke Objek Pointer
Variabel interface{} bisa menyimpan data apa saja, termasuk data objek, pointer,
ataupun gabungan keduanya. Di bawah ini merupakan contoh penerapan interface
untuk menampung data objek pointer.
*/
type Perosnal struct {
	Name   string
	Age    int
	Hobise []string
}

func (p *Perosnal) GetData() {
	fmt.Println("======== Interface Kosong")
	fmt.Println("Name: ", p.Name)
	fmt.Println("Age: ", p.Age)
	fmt.Println("Hobies: ", p.Hobise)
}
