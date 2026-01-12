package main

import (
	"fmt"

	"ybuilds.in/todo-app/model"
	"ybuilds.in/todo-app/util"
)

func main() {
	todoText := util.GetData()

	todo, error := model.NewTodo(todoText)

	if error != nil {
		fmt.Println(error)
	}

	error = util.SaveData(todo)

	todoText, error = model.Read()

	if error != nil {
		fmt.Println(error)
	}

	fmt.Println("Todo from file: " + todoText)
}
