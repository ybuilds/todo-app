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

	todo.DisplayTodo()

	error = todo.SaveTodo()

	if error != nil {
		fmt.Println(error)
	} else {
		fmt.Println("Todo saved successfully")
	}
}
