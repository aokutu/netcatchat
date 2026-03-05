package main

import (
	"fmt"
	"os"

	"netcatchat/server"
)

// just an intro main file

func main() {
	args := os.Args
	if len(args) == 2 && (args[1] == "-h" || args[1] == "--help") {
		data, err := os.ReadFile("instructions.txt")
		if err != nil {
			fmt.Println("Error reading instructions.txt:", err)
			return
		}
		fmt.Println(string(data))
		return
	}
	server.RunServer()
}
