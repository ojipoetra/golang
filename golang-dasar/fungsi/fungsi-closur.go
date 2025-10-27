package fungsi

/*
fungsi closure adalah suatu anonimus function (atau fungsi tanpa nama)
yang dapat di simpen dalam variable
*/
var GetMaxMin = func(numbers ...int) (int, int) { // fungsi tidak memiliki nama
	var min, max int //Mendeklarasikan dua variabel min dan max bertipe int. Nilai awalnya adalah 0.
	for index, value := range numbers {
		switch {
		case index == 0:
			max, min = value, value
		case value > max:
			max = value
		case value < min:
			min = value
		}
	}
	return min, max
}
