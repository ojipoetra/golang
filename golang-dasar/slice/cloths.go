package slice

import "fmt"

var cloths = []string{"shirt", "pants", "hat", "shoes"}
var clothes2 = cloths[3:4] // slice dengan panjang element 2
//angka pertama adalah index sedangkan angka ke dua adalah panjang element nya
// index di mulai dari 0 sedangkan element di mulai dari 1

func Clothes() {
	fmt.Println("Cloths = ", clothes2)
}