package client

import (
	"fmt"
	"strings"
)

func handleNameChange(message string, senderName string) (string, bool) {
	parts := strings.SplitN(message, " ", 2)
	if parts[0] == "chname" || parts[0] == "--chname" || parts[0] == "-chn" {
		if len(parts) != 2 {
			broadcastMessageToUser("Usage: chname <new_name>", senderName)
			return "", false
		}
		newName := strings.TrimSpace(parts[1])
		if newName == "" {
			broadcastMessageToUser("New name cannot be empty.", senderName)
			return "", false
		}

		if !changeName(senderName, newName) {
			broadcastMessageToUser("Name already taken. Choose a different name.", senderName)
			return "", false
		}

		broadcastMessageToUser(fmt.Sprintf("You successfully changed your name to %s.", newName), newName)
		return newName, true
	}
	return "", false
}

func changeName(oldName, newName string) bool {
	clientsMutex.Lock()

	if _, exists := clients[newName]; exists {
		clientsMutex.Unlock()
		return false
	}

	conn := clients[oldName]
	delete(clients, oldName)
	clients[newName] = conn

	clientsMutex.Unlock()

	broadcastSystemMessage(fmt.Sprintf("%s has changed their name to %s.", oldName, newName), newName)
	return true
}
