package client

/**

You can change the above package name to main if you want to run this file directly,
but I recommend keeping it as client and running it with `go run client/main.go` from the root directory of the project.

the client package name is so that we can import
other client-related files (like clientHandler.go) without circular imports, and it keeping the code organized.

comments by: whoever made the update. :D

*/

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"

	"netcatchat/check"
	//  "time"
)

func main() {
	// Connect to the server
	port, hostIp, err := check.ClientArguments()
	if err != nil {
		fmt.Println(err)
		return
	}
	conn, err := net.Dial("tcp", hostIp+fmt.Sprintf("%d", port))
	if err != nil {
		fmt.Println("CONNECTION FAILED:", err)
		os.Exit(1)
	}
	defer conn.Close() // FIXED: Move defer here!

	// Show logo
	logobyte, _ := os.ReadFile("logo")
	fmt.Println(string(logobyte))

	fmt.Println("[ENTER YOUR NAME]:")
	reader := bufio.NewReader(os.Stdin)
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	// Send name ONCE with newline
	fmt.Printf("Sending name: %s\n", name)

	_, err = conn.Write([]byte(name + "\n")) // FIXED: Single send + \n
	if err != nil {
		fmt.Println("Send failed:", err)
		return
	}

	fmt.Print(name, " : ")

	go Loadchats(conn)

	Chatmeg(name, conn)
}

func Loadchats(conn net.Conn) {
	// Read server responses
	for {
		buf := make([]byte, 1024)
		n, err := conn.Read(buf)
		if err != nil {
			fmt.Println("Connection closed:", err)
			return
		}
		fmt.Print(string(buf[:n]))
	}
}

func Chatmeg(name string, conn net.Conn) {
	reader := bufio.NewReader(os.Stdin)

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Input error:", err)
			return
		}

		message = strings.TrimSpace(message)

		// Send with newline
		_, err = conn.Write([]byte(message + "\n"))
		if err != nil {
			fmt.Println("Send error:", err)
			return
		}
	}
}
