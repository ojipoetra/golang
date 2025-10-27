package refleksion

import (
	"fmt"
	"reflect"
	"strings"
)

/*
Reflect
Reflection adalah teknik untuk inspeksi variabel,
mengambil informasi dari suatu variabel untuk dilihat
metadatanya atau untuk keperluan manipulasi. Cakupan informasi
yang bisa didapatkan lewat reflection sangat luas, seperti melihat
struktur variabel, tipe, nilai pointer, dan banyak lagi.
*/

/*
Fungsi reflect.ValueOf() akan mengembalikan objek dalam tipe reflect.
Value, yang berisikan informasi yang berhubungan dengan nilai/data variabel yang diinspeksi.

Sedangkan reflect.TypeOf() mengembalikan objek dalam tipe reflect.Type.
Objek tersebut berisikan informasi yang berhubungan dengan tipe data variabel yang diinspeksi.
*/

// Contoh penggunaan reflect
// Mencari Tipe Data & Value Menggunakan Reflect

func Farm() {
	// var data = 10
	// var data = "Hello World"
	var data = "Hello World"

	// Mengambil tipe data
	typeOfData := reflect.TypeOf(data)
	fmt.Println("tipe  variabel :", typeOfData.Kind()) // hasilnya string

	// Mengambil value
	valueOfData := reflect.ValueOf(data)
	fmt.Println("Value: ", valueOfData) // isi data

	// Mengambil nilai dari value
	// for i := 0; i < valueOfData.Len(); i++ {
	// 	fmt.Println("Value: ", valueOfData.Index(i))
	// }
}

type Foo struct {
	A int `tag1:"First Tag" tag2:"Second Tag"`
	B string
}

func Example(t reflect.Type, depth int) {
	fmt.Println(strings.Repeat("\t", depth), t.Name(), "and kind is", t.Kind())
	switch t.Kind() {
	case reflect.Array, reflect.Chan, reflect.Map, reflect.Slice:
		fmt.Println(strings.Repeat("\t", depth+1), "Contains type: ")
		Example(t.Elem(), depth)
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			fild := t.Field(i)
			fmt.Println(strings.Repeat("\t", depth+1), fild.Name, "and kind is", fild.Type.Kind())
			if fild.Tag != "" {
				fmt.Println(strings.Repeat("\t", depth+1), "Tag: ", fild.Tag)
				fmt.Println(strings.Repeat("\t", depth+1), "Tag 1 is: ", fild.Tag.Get("tag1"), "Tag 2 is: ", fild.Tag.Get("tag2"))
			}
		}
	}
}
