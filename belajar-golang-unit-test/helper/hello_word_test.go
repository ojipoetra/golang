package helper

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHelloWord(t *testing.T) {
	result := HelloWord("John")
	if result != "Hello John" {
		panic("result is not Hello John, got " + result) // tidak disanrankan menggunakan panic
	}
}

func TestHelloWordBerhasil(t *testing.T) {
	result := HelloWord("John")
	if result != "Hello John" {
		t.Error("Harusnya Hello John, Bukan " + result) // menggunakan t.Error untuk melaporkan kesalahan
	}
	fmt.Println("Berhasil")
}

func TestHelloWordWithEmptyName(t *testing.T) {
	result := HelloWord("") // menguji dengan nama kosong
	if result != "Hello World" {
		t.Fatal("Harusnya Hello John, got " + result) // menggunakan t.Fatal untuk melaporkan kesalahan
	}
	fmt.Println("Gagal, tapi tetap lanjut") // Tidak akan dieksekusi jika t.Fatal dipanggil
}

// menggunakan assertions untuk menguji

/*
menggunakan metode assert dari package testify untuk memeriksa kesamaan hasil
assert akan memanggil t.Fail() jika hasilnya tidak sesuai, tapi tetap melanjutkan eksekusi test
sampai selesai
*/
func TestHelloWordWithAssertions(t *testing.T) {
	result := HelloWord("Jhon")
	assert.Equal(t, "Hello Jhon", result, "Hasilnya harus Hello Jhon") // menggunakan assert.Equal untuk memeriksa kesamaan
	fmt.Println("Selesai menjalankan TestHelloWordWithAssertions")
}

/*
menggunakan metode require dari package testify untuk memeriksa kesamaan hasil
methode require akan memanggil t.FailNow() jika hasilnya tidak sesuai
dan code program akan berhenti dieksekusi
*/

func TestHelloWordWithRequire(t *testing.T) {
	result := HelloWord("Jhon")
	require.Equal(t, "Hello Jhon", result, "Hasilnya harus Hello Jhon")

	fmt.Println("Selesai menjalankan TestHelloWordWithRequire") // code yang tidak akan dieksekusi jika require gagal
}

// Skip() di gunakan untuk melewati test
func TestHelloWordSkip(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping test in short mode") // melewati test jika mode singkat
	} else if runtime.GOOS == "darwin" {
		t.Skip("Skipping test on Windows") // melewati test jika sistem operasi adalah Windows
	}
	result := HelloWord("Jhon")
	require.Equal(t, "Hello Jhon", result, "Hasilnya harus Hello Jhon")

	fmt.Println("Selesai menjalankan TestHelloWordSkip") // code yang tidak akan dieksekusi jika skip dipanggil
}

func BenchmarkHelloWord(b *testing.B) {
	for i := 0; i < b.N; i++ {
		HelloWord("Jhon")
	}
}

// sub-benchmark
func BenchmarkHelloWordWithSubBenchmark(b *testing.B) {
	b.Run("Eko", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			HelloWord("Eko")
		}
	})
	b.Run("Jhon", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			HelloWord("Jhon")
		}
	})
}

// table benchmark
func BenchmarkHelloWordTable(b *testing.B) {
	benchmarks := []struct {
		name    string
		request string
	}{
		{name: "HelloWord(Eko)", request: "Eko"},
		{name: "HelloWord(Jhon)", request: "Jhon"},
	}

	for _, benchmark := range benchmarks {
		b.Run(benchmark.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				HelloWord(benchmark.name)
			}
		})
	}
}
