package main

import (
	"encoding/json"
	"fmt"
	"testing"
)

type Customer struct {
	Name    string   `json:"name"`
	Age     int      `json:"age"`
	Address string   `json:"address"`
	Telp    string   `json:"telp"`
	Hobies  []string `json:"hobies"`
	Married bool     `json:"married"`
}

func TestObjectJson(t *testing.T) {
	customer := Customer{
		Name:    "Fahruroji",
		Age:     29,
		Address: "Kp. Parage panjang",
		Hobies:  []string{"Coding", "Reading", "Swiming"},
		Married: true,
	}
	bytes, err := json.Marshal(customer)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(bytes))
}
