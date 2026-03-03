package main

import (
	"fmt"
	"os"
)

// just an intro main file

func main() {
	data, err := os.ReadFile("instructions.txt")
	if err != nil {
		fmt.Println("Error reading instructions.txt:", err)
		return
	}
	fmt.Println(string(data))
}
