package main

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestMapDecode(t *testing.T) {
	jsonString := `{"name":"Fahruroji", "age":29, "address":"Kp. parage panjang", "hobies":["coding", "writing", "swiming"]}`
	jsonBytes := []byte(jsonString)
	var result map[string]interface{}
	json.Unmarshal(jsonBytes, &result)
	fmt.Println(result)
	fmt.Println(result["name"])
	fmt.Println(result["age"])
	fmt.Println(result["address"])
	fmt.Println(result["hobies"])
}

func TestMapEncode(t *testing.T) {
	data := map[string]interface{}{
		"name":    "Fahruroji",
		"age":     29,
		"address": "Kp. parage panjang",
		"hobies":  []string{"coding", "writing", "swiming"},
	}
	bytes, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(bytes))
}
