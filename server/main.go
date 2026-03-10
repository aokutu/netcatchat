package server

import (
	"fmt"
	"log"
	"net"
	"os"
	"sync"

	"netcatchat/check"
	"netcatchat/client"
)

var (
	lk sync.Mutex
)

func RunServer() {
	port, err := check.ServerArguments()
	if err != nil {
		fmt.Println(err)
		return
	}

	lk.Lock()
	chatTextFile := fmt.Sprintf("datatexts/%d-chat.txt", port)
	if _, err := os.Stat(chatTextFile); os.IsNotExist(err) {
		os.Create(chatTextFile)
	}
	lk.Unlock()

	listen, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		fmt.Printf("CHAT SERVER NOT STARTED - Error: %v\n", err)
		os.Exit(1)
	}
	defer listen.Close()

	fmt.Printf("Server started on port %d\n", port)

	for {
		conn, err := listen.Accept()
		if err != nil {
			continue
		}

		log.Println("New client connected:", conn.RemoteAddr())
		go client.HandleClient(conn, &lk, chatTextFile)
	}
}
