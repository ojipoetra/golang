package main

import (
	"encoding/json"
	"fmt"
	"testing"
)

func logJson(data interface{}) {
	bytes, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(bytes))
}
func TestMarshal(t *testing.T) {
	data := map[string]interface{}{
		"Name":    "Alice",
		"Age":     30,
		"City":    "Wonderland",
		"hobbies": []string{"Reading", "Adventuring", "Coding"},
	}
	logJson(data)
	// logJson(data)
	// logJson("Eko")
	// logJson(1)
	// logJson(true)
	// logJson([]string{"Eko", "Kurniawan", "Khanedi"})
}
