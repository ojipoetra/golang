package main

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestDecodeJSON(t *testing.T) {
	jsonString := `{"Name":"Fahruroji","Age":29,"Address":"Kp. Parage panjang","Hobies":["Coding","Reading","Swiming"],"Married":true}`
	jsonBytes := []byte(jsonString)
	customer := &Customer{}
	err := json.Unmarshal(jsonBytes, customer)
	if err != nil {
		t.Fatalf("Failed to decode JSON: %v", err)
	}
	fmt.Println(customer.Name)
	fmt.Println(customer.Age)
	fmt.Println(customer.Address)
}
