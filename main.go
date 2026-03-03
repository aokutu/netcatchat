package main

import (
	"fmt"
	"os"
)

func main() {
	data, err := os.ReadFile("instructions.txt")
	if err != nil {
		fmt.Println("Error reading instructions.txt:", err)
		return
	}
	fmt.Println(string(data))
}