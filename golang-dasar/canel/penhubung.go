package canel

import "fmt"

/*
Channel digunakan untuk menghubungkan goroutine satu dengan goroutine lain
dengan mekanisme serah terima data, jadi harus ada data yang dikirim dari
goroutine A untuk kemudian diterima di goroutine B.
*/

/*
Penerapan Channel
Channel berbentuk variabel, dibuat dengan menggunakan kombinasi keyword make dan chan.
*/

var Message = make(chan string) // Channel untuk string

func SayHello(name string) {
	var data = fmt.Sprintf("Hello %s", name)
	Message <- data
}

/*
Channel Sebagai Tipe Data Parameter
Variabel channel bisa di-pass ke fungsi lain via parameter.
Cukup tambahkan keyword chan pada deklarasi parameter agar
operasi pass channel variabel bisa dilakukan.
*/

func SayHelloChannel(Name chan string) {
	fmt.Println(<-Name)
}

/*
Eksekusi Goroutine Pada
 IIFE
Eksekusi goroutine tidak harus pada fungsi atau closure yang sudah terdefinisi.
Sebuah IIFE juga bisa dijalankan sebagai goroutine baru.
Caranya dengan langsung menambahkan keyword go pada waktu deklarasi-eksekusi IIFE-nya.
*/
