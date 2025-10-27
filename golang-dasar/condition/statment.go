package condition

import "fmt"

var Umur int = 20

func Angka() {
	if Umur == 19 {
		fmt.Println("maaf kamu belum cukup umur")
	} else if Umur > 19 {
		fmt.Println("yeh, kamu memasuki kriteria")
	}
}

