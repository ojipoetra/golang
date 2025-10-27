package main

import (
	"encoding/json"
	"os"
	"testing"
)

func TestEncoder(t *testing.T) {
	writer, _ := os.Create("customerwrite.json")
	encoder := json.NewEncoder(writer)
	customer := Customer{
		Name:    "Fahruroji",
		Address: "Kp. parage panjang",
		Telp:    "088223931865",
		Hobies:  []string{"coding", "writing", "swiming"},
		Married: true,
	}
	encoder.Encode(customer)
}
