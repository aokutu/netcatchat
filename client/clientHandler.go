package client

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"sync"
)

var chatTextFile string

func HandleClient(c net.Conn, lk *sync.Mutex, txtFile string) {
	chatTextFile = txtFile
	defer func() {
		c.Close()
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
			broadcastSystemMessage(fmt.Sprintf("%s has left our chat.", disconnectedUser), disconnectedUser)
		}
	}()

	logobyte, _ := os.ReadFile("logo")
	c.Write(logobyte)
	if len(clients) == 10 {
		c.Write([]byte("\n[OUR SERVER IS FULL] - Try again later.\n"))
		return
	}
	c.Write([]byte("\n[ENTER YOUR NAME]: "))

	reader := bufio.NewReader(c)

	name, err := reader.ReadString('\n')
	if err != nil {
		log.Println("Failed to read name from client:", c.RemoteAddr(), err)
		return
	}
	name = strings.TrimSpace(name)

	if name == "" {
		c.Write([]byte("Name cannot be empty. Disconnecting.\n"))
		return
	}

	clientsMutex.Lock()
	if _, exists := clients[name]; exists {
		clientsMutex.Unlock()
		c.Write([]byte("Name already taken. Disconnecting.\n"))
		return
	}
	clients[name] = c
	clientsMutex.Unlock()

	log.Printf("Client registered: %s", name)

	lk.Lock()
	history, err := os.ReadFile(chatTextFile)
	lk.Unlock()
	if err == nil && len(history) > 0 {
		c.Write(history)
	}

	broadcastSystemMessage(fmt.Sprintf("%s has joined our chat.", name), name)

	// Send initial prompt
	c.Write([]byte(formatPrompt(name)))

	// Read messages from this client
	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			log.Println("Client disconnected:", c.RemoteAddr(), err)
			return
		}

		message = strings.TrimSpace(message)
		if message == "" {
			c.Write([]byte(formatPrompt(name)))
			continue
		}

		if newName, changed := handleNameChange(message, name); changed {
			name = newName
			c.Write([]byte("\r\033[K" + formatPrompt(name)))
			continue
		}

		chatLine := fmt.Sprintf("[%s] [%s] : %s", formatTimestamp(), name, message)

		saveMessage(chatLine, lk)

		// shout to all other users :P
		broadcastChatMessage(chatLine, name)

		c.Write([]byte(formatPrompt(name)))
	}
}
