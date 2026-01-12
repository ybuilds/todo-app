package util

import (
	"bufio"
	"fmt"
	"os"
)

func GetText(prompt string) (string, error) {
	scanner := bufio.NewReader(os.Stdin)

	fmt.Printf("%s: ", prompt)
	value, error := scanner.ReadString('\n')

	if error != nil {
		return "", error
	}

	return value, nil
}

func GetData() string {
	todoText, error := GetText("What do you want to do?")

	if error != nil {
		fmt.Println(error)
	}
	return todoText
}
