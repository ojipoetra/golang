package maps

/*
map terdiri dari key dan value
Penggunaan Map
Cara pengaplikasian map cukup mudah, dengan menuliskan keyword map diikuti
tipe data key dan value-nya. Silakan perhatikan contoh di bawah ini agar lebih jelas.

*/

var employe = map[int]string{1: "Budi", 2: "Siti", 3: "Joko"} // cara

func Office() {
	manager := map[int]string{}
	manager[1] = "Fahruroji"
	manager[2] = "Fahmi"
	manager[3] = "John Doe"

	// Iterating over the map to print only values
	// for _, v := range employe {
	// 	println("Name : ", v)
	// }

	// Iterating over the map to print both keys and values
	for i, v := range manager {
		println("ID : ", i, "Name : ", v)
	}

	/*
			Deleting Map Items
			The delete() function is used to remove an item with a specific key from a map variable.
		  	argument pemanggilan fungsi delete()
	*/

	// delete(employe, 1) // Menghapus item dengan key 1

	// for _, v := range employe{ // Hanya mengambil value
	// 	println("Name : ", v)
	// }
}
