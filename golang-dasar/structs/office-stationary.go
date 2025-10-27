package structs

import "fmt"

type officestationary struct {
	papper string
	pen    string
	pencil string
}

// penerapan struct untuk membuat objek
/*
Struct officestationary yang sudah disiapkan di atas kita gunakan untuk membuat variabel objek.
Variabel tersebut tipe datanya adalah need. Kemudian dari variabel object, kita bisa
mengakses isi property variabel
*/
func Office() {
	// membuat objek dari struct
	need := officestationary{
		papper: "A4",
		pen:    "Pilot",
		pencil: "2B",
	}

	println("Papper: ", need.papper)
	println("Pen: ", need.pen)
	println("Pencil: ", need.pencil)
}

/*
Inisialisasi Object Struct
Cara inisialisasi variabel objek adalah dengan menuliskan nama struct yang telah dibuat
diikuti dengan kurung kurawal. Nilai masing-masing property bisa diisi pada saat inisialisasi.
*/

func InitObjectStruct() {
	// membuat objek dari struct
	need1 := officestationary{}
	need1.papper = "A5"
	need1.pencil = "3B"

	need2 := officestationary{pen: "Faber Castell"}

	println("Papper: ", need1.papper)
	println("Pen: ", need2.pen)
	println("Pencil: ", need1.pencil)
}

/*
Variabel Objek Pointer
Objek yang dibuat dari tipe struct bisa diambil nilai pointer-nya,
dan bisa disimpan pada variabel objek yang bertipe struct pointer
*/
func VariableObjectPointer() {
	// membuat objek dari struct
	need1 := officestationary{pen: "Joyko", papper: "F4", pencil: "2B"}

	var needPointer *officestationary = &need1 // mengambil pointer dari need1

	fmt.Println("Papper: ", needPointer.papper)
	fmt.Println("Pen: ", needPointer.pen)
	fmt.Println("Pencil: ", needPointer.pencil)
}
