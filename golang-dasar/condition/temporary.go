package condition

import "fmt"

var Point = 8840.0


func Temp() {
	// percent := Point / 100

	// if percent >= 70 {
	// 	fmt.Println(percent, "% perfect!")
	// }

	if percent := Point / 100; percent >= 100 {
		fmt.Printf("%.1f%s perfect!\n", percent, "%")
	} else if percent >= 70 {
		fmt.Printf("%.1f%s good\n", percent, "%")
	} else {
		fmt.Printf("%.1f%s not bad\n", percent, "%")
	}
}
