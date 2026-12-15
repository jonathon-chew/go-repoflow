package git_utils

import (
	"bufio"
	"log"
	"os"
	"strings"
)

func GetUserInput(message []byte) (string, error) {

	if message[len(message)-1] == '\n' {
		os.Stdout.Write(message)
	} else {
		os.Stdout.Write(message)
		os.Stdout.Write([]byte("\n"))
	}

	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal(err)
		return "", err
	}
	var userInput string

	userInput = line

	if strings.Contains(line, "\n") {
		userInput = strings.ReplaceAll(userInput, "\n", "")
	}

	if strings.Contains(line, "\r") {
		userInput = strings.ReplaceAll(userInput, "\r", "")
	}

	return userInput, nil
}
