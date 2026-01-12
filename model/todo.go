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

func (todo *Todo) DisplayTodo() {
	fmt.Println("New Todo: " + todo.Text)
}

func (todo *Todo) SaveTodo() error {
	data, error := json.Marshal(todo)

	if error != nil {
		return error
	}

	return os.WriteFile("data/todo.json", data, 0644)
}
