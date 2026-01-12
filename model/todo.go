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
	todoSlice, error := read()

	if error != nil {
		return error
	}

	todoSlice = append(todoSlice, *todo)

	data, error := json.Marshal(todoSlice)

	return os.WriteFile("data/todo.json", data, 0644)
}

func read() ([]Todo, error) {
	var todo []Todo

	byteTodo, error := os.ReadFile("data/todo.json")

	if error != nil {
		return nil, error
	}

	json.Unmarshal(byteTodo, &todo)

	return todo, nil
}

func Read() ([]Todo, error) {
	var todo []Todo

	byteTodo, error := os.ReadFile("data/todo.json")

	if error != nil {
		return nil, error
	}

	error = json.Unmarshal(byteTodo, &todo)

	if error != nil {
		return nil, error
	}

	return todo, nil
}
