package client

import (
	"fmt"
	"log"
	"net"
	"os"
	"sync"
	"time"
)

var (
	clients      = make(map[string]net.Conn) // map to track connected clients
	clientsMutex sync.Mutex
)

func formatPrompt(name string) string {
	return fmt.Sprintf("[%s] [%s] : ",
		formatTimestamp(), name)
}

func formatTimestamp() string {
	t := time.Now()
	return fmt.Sprintf("%04d-%02d-%02d %02d:%02d:%02d",
		t.Year(), t.Month(), t.Day(),
		t.Hour(), t.Minute(), t.Second())
}

func broadcastChatMessage(chatLine string, senderName string) {
	clientsMutex.Lock()
	defer clientsMutex.Unlock()

	for uname, conn := range clients {
		if uname != senderName {
			conn.Write([]byte("\r\033[K" + chatLine + "\n" + formatPrompt(uname)))
		}
	}
}

func broadcastMessageToUser(message string, includeUser string) {
	systemMsg := fmt.Sprintf("[%s] [System] : %s", formatTimestamp(), message)

	clientsMutex.Lock()
	defer clientsMutex.Unlock()

	for uname, conn := range clients {
		if uname == includeUser {
			conn.Write([]byte("\r\033[K" + systemMsg + "\n"))
		}
	}
}

func broadcastSystemMessage(message string, excludeUser string) {
	systemMsg := fmt.Sprintf("[%s] [System] : %s", formatTimestamp(), message)

	clientsMutex.Lock()
	defer clientsMutex.Unlock()

	for uname, conn := range clients {
		if uname != excludeUser {
			conn.Write([]byte("\r\033[K" + systemMsg + "\n" + formatPrompt(uname)))
		}
	}
}

func saveMessage(chatLine string, lk *sync.Mutex) {
	lk.Lock()
	defer lk.Unlock()
	f, err := os.OpenFile(chatTextFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Println("Failed to open chat.txt:", err)
		return
	}
	defer f.Close()
	f.Write([]byte(chatLine + "\n"))
}
