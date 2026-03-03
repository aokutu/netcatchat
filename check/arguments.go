package check

import (
	"errors"
	"os"
	"strconv"
)

func ServerArguments() (int, error) {
	port := 0
	args := os.Args

	if len(args) < 2 {
		port = 8989
	}
	if len(args) == 2 {
		p, err := strconv.Atoi(args[1])
		if err != nil {
			return -1, errors.New("[USAGE]: ./TCPChat $port")
		}
		port = p
	}
	if len(args) > 2 {
		return -1, errors.New("[USAGE]: ./TCPChat $port")
	}
	return port, nil
}

func ClientArguments() (int, string, error) {
	port := 0
	hostIp := ""
	args := os.Args

	if len(args) < 2 {
		hostIp = "localhost"
		port = 8989
	}
	if len(args) == 2 {
		return -1, "", errors.New("[USAGE]: ./nc $host_ip $port")
	}
	if len(args) == 3 {
		hostIp = args[1]
		p, err := strconv.Atoi(args[2])
		if err != nil {
			return -1, "", errors.New("[USAGE]: ./nc $host_ip $port : wrong port format")
		}
		port = p
	}
	if len(args) > 3 {
		return -1, "", errors.New("[USAGE]: ./nc $host_ip $port: too many arguments")
	}
	return port, hostIp, nil
}
