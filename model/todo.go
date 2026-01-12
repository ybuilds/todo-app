package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type Todo struct {
	Text string `json:"text"`
}

func NewTodo(text string) (*Todo, error) {
	if text == "" {
		return &Todo{}, errors.New("Todo text is empty")
	}
	return &Todo{Text: text}, nil
}

func (todo *Todo) Display() {
	fmt.Println("New Todo: " + todo.Text)
}

func (todo *Todo) Save() error {
	data, error := json.Marshal(todo)

	if error != nil {
		return error
	}

	return os.WriteFile("data/todo.json", data, 0644)
}

func Read() (string, error) {
	var todo Todo

	jsonData, error := os.ReadFile("data/todo.json")

	if error != nil {
		return "", error
	}

	json.Unmarshal(jsonData, &todo)

	return todo.Text, nil
}
