package helper

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHitung(t *testing.T) {
	result := Hitung(2, 3)
	assert.Equal(t, 5, result, "Hasilnya harus 5")
	fmt.Println("Berasil")
	resultKali := HitungKali()
	assert.NotEqual(t, 6, resultKali, "Hasilnya tidak boleh dari 5, harus 5")
	fmt.Println("Gagal")

}
