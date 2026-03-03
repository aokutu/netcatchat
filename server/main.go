package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"netcatchat/check"
)

var lk sync.Mutex

var (
	clients      = make(map[string]net.Conn)
	clientsMutex sync.Mutex
)

func main() {
	port, err := check.ServerArguments()
	if err != nil {
		fmt.Println(err)
		return
	}

	lk.Lock()
	rawdata, err := os.ReadFile("chat.txt")
	lk.Unlock()
	if err != nil {
		os.Create("chat.txt")
	}

	listen, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", port))
	if err != nil {
		fmt.Printf("CHAT SERVER NOT STARTED - Error: %v\n", err)
		os.Exit(0)
	}

	fmt.Println(string(rawdata)) // Initial chat display

	for {
		conn, err := listen.Accept()
		if err != nil {
			continue
		}

		logobyte, _ := os.ReadFile("logo")

		_, err = conn.Write([]byte(logobyte))
		if err != nil {
			log.Println("Failed to send system message to client:", err)
		}
		_, err = conn.Write([]byte("\n[ENTER YOUR NAME]: "))
		if err != nil {
			log.Println("Failed to send system message to client:", err)
		}

		log.Println("New client connected:", conn.RemoteAddr())

		// Start a goroutine for this client
		go handleClient(conn)
	}
}

func handleClient(c net.Conn) {
	defer func() {
		c.Close()
		// Handle client disconnection
		clientsMutex.Lock()
		var disconnectedUser string
		for name, conn := range clients {
			if conn == c {
				disconnectedUser = name
				delete(clients, name)
				break
			}
		}
		clientsMutex.Unlock()

		if disconnectedUser != "" {
			broadcastSystemMessageExcept(fmt.Sprintf("%s has left our chat.", disconnectedUser), disconnectedUser)
		}
	}()

	reader := bufio.NewReader(c)

	// Read client name once
	name, err := reader.ReadString('\n')
	if err != nil {
		log.Println("Failed to read name from client:", c.RemoteAddr(), err)
		return
	}
	name = strings.TrimSpace(name)
	log.Printf("Client connected with name: %s", name)

	clientsMutex.Lock()
	clients[name] = c
	clientsMutex.Unlock()

	// Send join notification to OTHER clients only
	broadcastSystemMessageExcept(fmt.Sprintf("%s has joined our chat.", name), name)

	// ---- Broadcast loop for this client ----
	go func() {
		lastLen := 0
		for {
			lk.Lock()
			rawdata, err := os.ReadFile("chat.txt")
			if err != nil {
				log.Println("Failed to read chat.txt:", err)
				lk.Unlock()
				return
			}

			if len(rawdata) > lastLen {
				_, err := c.Write(rawdata[lastLen:])
				if err != nil {
					log.Println("Client disconnected:", c.RemoteAddr(), err)
					lk.Unlock()
					return
				}
				lastLen = len(rawdata)
			}
			lk.Unlock()
			time.Sleep(1 * time.Second)
		}
	}()

	// ---- Loop to read messages from this client ----
	for {

		message, err := reader.ReadString('\n')
		if err != nil {
			log.Println("Client disconnected:", c.RemoteAddr(), err)
			return
		}

		message = strings.TrimSpace(message)
		if message == "" {
			continue
		}

		ProcessMessage(name, message, &lk)
	}
}

// ----- broadcastSystemMessageExcept function -----
func broadcastSystemMessageExcept(message string, excludeUser string) {
	currenttime := time.Now()
	currentdatetime := fmt.Sprintf("[%04d-%02d-%02d %02d:%02d:%02d]",
		currenttime.Year(), currenttime.Month(), currenttime.Day(),
		currenttime.Hour(), currenttime.Minute(), currenttime.Second())

	systemMsg := fmt.Sprintf("%s [System] : %s\n", currentdatetime, message)

	clientsMutex.Lock()
	defer clientsMutex.Unlock()

	for name, conn := range clients {
		if name != excludeUser {
			_, err := conn.Write([]byte(systemMsg))
			if err != nil {
				log.Println("Failed to send system message to client:", err)
			}
		}
	}
}

// ----- ProcessMessage function -----
func ProcessMessage(name string, message string, lk *sync.Mutex) {
	currenttime := time.Now()
	currentdatetime := fmt.Sprintf("[%04d-%02d-%02d %02d:%02d:%02d]",
		currenttime.Year(), currenttime.Month(), currenttime.Day(),
		currenttime.Hour(), currenttime.Minute(), currenttime.Second())

	name = "[" + name + "]"
	newdata := []byte(currentdatetime + " " + name + " : " + message + "\n")
	lk.Lock()
	defer lk.Unlock()
	f, err := os.OpenFile("chat.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Println("Failed to open chat.txt for append:", err)
		return
	}
	defer f.Close()
	if _, err := f.Write(newdata); err != nil {
		log.Println("Failed to write to chat.txt:", err)
	}
}
