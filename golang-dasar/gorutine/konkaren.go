package gorutine

/*
Goroutine secara konsep mirip seperti thread,
meskipun sebenarnya berbeda. Sebuah native thread bisa
berisikan sangat banyak goroutine. Mungkin lebih pas kalau
goroutine disebut sebagai mini thread. Goroutine sangat ringan,
hanya dibutuhkan sekitar 2kB memori saja untuk satu buah goroutine.
Eksekusi goroutine bersifat asynchronous, menjadikannya tidak saling
tunggu dengan goroutine lain.
*/

import "fmt"

func Konkaren(till int, message string) {
	for i := 0; i < till; i++ {
		fmt.Println((i + 1), message)
	}
}
