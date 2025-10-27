package helper

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSubTest(t *testing.T) {
	t.Run("Eko", func(t *testing.T) {
		result := HelloWord("Eko")
		require.Equal(t, "Hello Eko", result, "Hasilnya hasrus Hello Eko")
	})
	t.Run("Kurniawan", func(t *testing.T) {
		result := HelloWord("Kurniawan")
		require.Equal(t, "Hello Kurniawan", result, "Hasilnya harus Hello Kurniawan")
	})
}

// table test
func TestHelloWordTable(t *testing.T) {
	tests := []struct {
		name     string
		resqust  string
		expected string
	}{
		{name: "Hello (Eko)", resqust: "Eko", expected: "Hello Eko"},
		{name: "Hello (Budi)", resqust: "Budi", expected: "Hello Budi"},
		{name: "Hello (Oji)", resqust: "Oji", expected: "Hello Oji"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := HelloWord(test.resqust)
			require.Equal(t, test.expected, result, "Hasilnya harus %s", test.expected)
		})
	}

}
