package pointer

// pointer adalah alamat memori dari suatu variabel
// misalnya variabel name = "Fahruroji"
// kemudian name tersebut hendak diganti  menjadi "Fahruroji ganteng"
// maka kita harus membuat variabel baru yang menampung alamat memori tersebut
// sehingga variabel name tidak hilang dan bisa digunakan lagi

//var name = "Fahruroji"
//var changeName = "Fahruroji ganterng"

//fmt.Print(name + "\n") // menampilkan nilai asli yang nilainya tidak berubah
//fmt.Print(changeName)  // mengkopi nilai dari variabel name

// output : Fahruroji
//          Fahruroji ganterng

// maka dengan menggunakan ponter kita bisa mengubah nilai asli dari variabel name
// dengan mennggunakan symbol * (bintang) untuk menandakan bahwa variabel tersebut adalah pointer

// berikut adalah contoh menggunakan pointer untuk mengubah nilai asli dari variabel name

// var name string = "Fahruroji"
// var changeName *string = &name

// *changeName = "Fahruroji ganteng"
// fmt.Print(name + "\n")
// fmt.Print(*changeName) // mengubah nilai dari variabel name

// output : Fahruroji ganteng
//          Fahruroji ganteng

// symbol * (bintang) adalah pointer yang menandakan bahwa variabel tersebut adalah pointer
// symbol & (dan) adalah alamat memori dari variabel name
// alamat memory dari variabel name adalah 0xc0000260b0 ini adalah sebuah nomor hexadecimal

// membuat pointer di funtion

type DataEmployee struct {
	Name    string
	Job     string
	Address string
}

func ChangeEmploye(employee *DataEmployee) {

	employee.Name = "Fahruroji"
	employee.Job = "Programmer"

}
