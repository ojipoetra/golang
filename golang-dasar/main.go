package main

import (
	"fmt"
	"golang-dasar/canel"
	"golang-dasar/fungsi"
	"golang-dasar/gorutine"
	"golang-dasar/interfaces"
	"golang-dasar/method"
	"golang-dasar/pointer"
	"golang-dasar/refleksion"
	"golang-dasar/structs"
	"reflect"
	"runtime"
)

func main() {
	// condition.Angka()
	// condition.Temp()
	// condition.NilaiUjian()
	// condition.NilaiKompetensi()
	// condition.Diskon()

	// loop.Fruits()
	// array.Furniture()
	// array.Electronic()

	// slice.Clothes()
	// maps.Office()

	fungsi.Mart("Kulkas", 5000000)
	fungsi.DividerNumber(10, 0)
	fungsi.DividerNumber(2, 10)

	// fungsi.Calculate(15)
	average := fungsi.Calculation(20, 10, 45, 100, 80, 75, 81, 1)
	var message = fmt.Sprintf("Average: %.2f", average)
	println(message)

	fungsi.Hobies("Fahruroji", "Reading, Coding", "Gaming", "Traveling", "Cooking")
	data := []int{1, 2, 3, 4, 5, 6, 100, 7, 8, 9, 10}
	min, max := fungsi.GetMaxMin(data...)
	fmt.Printf("Data: %v\nmin : %v\nmax : %v\n", data, min, max)
	// println("Data: ", data, "\n", "min: ", min, "\n", "max: ", max) data tidak bisa di print

	changeData := pointer.DataEmployee{
		Name:    "",
		Job:     "",
		Address: "Rangkasbitung",
	}
	pointer.ChangeEmploye(&changeData)
	fmt.Println("Name: ", changeData.Name)
	fmt.Println("Job: ", changeData.Job)
	fmt.Println("Address: ", changeData.Address)

	structs.Office()
	structs.InitObjectStruct()
	structs.VariableObjectPointer()

	// Deklasrasi Method
	var accessories = method.Electronics{ // membuat objek dari struct
		Smartwatch: "Apple Watch",
	}
	accessories.Accessories() // memanggil method Accessories

	gadget := method.Electronics{Smartphone: "Iphone 14 Pro Max", Laptop: "Macbook Pro 16", Tablet: "Ipad Pro 12.9"} // membuat objek dari struct
	gadget.Gadget()                                                                                                  // memanggil method gadget                                                                                                // memanggil method Gadget

	Com := method.Electronics{}
	Com.Computer("Laptop") // memanggil method Computer

	// Interface
	var bangunDatar interfaces.Hitung

	bangunDatar = interfaces.Persegi{Sisi: 10.0}
	fmt.Println("======Persegi")
	fmt.Println("Luas :", bangunDatar.Luas())
	fmt.Println("Keliling :", bangunDatar.Keliling())

	bangunDatar = interfaces.Lingkaran{Diameter: 14.0}
	fmt.Println("====== Lingkaran")
	fmt.Println("Luas : ", bangunDatar.Luas())
	fmt.Println("Keliling : ", bangunDatar.Keliling())
	// fmt.Println("Jari-jari : ", bangunDatar.(interfaces.Lingkaran).JariJari())
	/*
		Untuk mengakses method yang tidak ter-definisi di interface,
		variabel-nya harus di-casting terlebih dahulu ke tipe asli variabel
		konkritnya (pada kasus ini tipenya lingkaran), setelahnya method akan bisa diakses.

		Cara casting objek interface sedikit unik, yaitu dengan menuliskan
		nama tipe tujuan dalam kurung, ditempatkan setelah nama interface dengan
		menggunakan notasi titik (seperti cara mengakses property, hanya saja ada
		tanda kurung nya). Contohnya bisa dilihat di kode berikut.
		Statement bangunDatar.(lingkaran) adalah contoh casting pada objek interface.
	*/
	var bangunDatar1 interfaces.Hitung = interfaces.Lingkaran{Diameter: 14.0}
	var bangunLingkaran interfaces.Lingkaran = bangunDatar1.(interfaces.Lingkaran)
	fmt.Println("Jari-jari : ", bangunLingkaran.JariJari())

	// Embedded Interface
	var hitungKubus interfaces.HitungPersegi = &interfaces.Kubus{Sisi: 4}
	fmt.Println("====== Kubus")
	fmt.Println("Luas : ", hitungKubus.Luas())
	fmt.Println("Keliling : ", hitungKubus.Keliling())
	fmt.Println("Volume :", hitungKubus.Volume())

	interfaces.GetData()
	interfaces.Students()

	// Casting Variabel Interface Kosong Ke Objek Pointer

	objekData := &interfaces.Perosnal{
		Name:   "Fahruroji",
		Age:    29,
		Hobise: []string{"Reading", "Coding", "Gaming"},
	}
	objekData.GetData()

	// Reflect
	refleksion.Farm()
	s1 := []int{1, 2, 3}
	greeting := "Hello Word"
	greetingPtr := &greeting
	f := refleksion.Foo{A: 10, B: "Say hello "}
	fp := &f

	s1Type := reflect.TypeOf(s1)
	gType := reflect.TypeOf(greeting)
	grpType := reflect.TypeOf(greetingPtr)
	fpType := reflect.TypeOf(fp)

	refleksion.Example(s1Type, 0)
	refleksion.Example(gType, 0)
	refleksion.Example(grpType, 0)
	refleksion.Example(fpType, 0)

	// Goroutine
	runtime.GOMAXPROCS(2)
	go gorutine.Konkaren(5, "menggunakan goroutine")
	gorutine.Konkaren(5, "tanpa goroutine")

	var input string
	fmt.Scanln(&input)

	// Channel
	go canel.SayHello("Fahruroji")
	go canel.SayHello("Eksa")
	go canel.SayHello("Madan")

	var message1 = <-canel.Message
	fmt.Println(message1)
	var message2 = <-canel.Message
	fmt.Println(message2)
	var message3 = <-canel.Message
	fmt.Println(message3)

	messagesChanel := make(chan string)
	for _, value := range []string{"Rosid", "Susi", "Eka", "Fahruroji"} {
		go func(who string) {
			data := fmt.Sprintf("Channel parameter %s", who)
			messagesChanel <- data
		}(value)
	}
	for i := 0; i < 4; i++ {
		canel.SayHelloChannel(messagesChanel)
	}

}
