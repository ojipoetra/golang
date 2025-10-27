package method

import "fmt"

type Electronics struct {
	Smartphone string
	Laptop     string
	Tablet     string
	Smartwatch string
}

func (e Electronics) Gadget() {
	fmt.Printf("Smartphone: %s\n", e.Smartphone)
}

func (e Electronics) Accessories() {
	fmt.Printf("Smartwatch: %s\n", e.Smartwatch)
}

func (e Electronics) Computer(Comm string) {
	fmt.Println("Computer: ------->", Comm)
}
