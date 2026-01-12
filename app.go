package main

import (
	"fmt"
	"os"

	"ybuilds.in/todo-app/model"
	"ybuilds.in/todo-app/util"
)

func main() {
	var choice int

	for true {
		fmt.Printf("1.Add 2.List 3.Exit: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			{
				todoText := util.GetData()

				todo, error := model.NewTodo(todoText)

				if error != nil {
					fmt.Println(error)
					break
				}

				error = util.SaveData(todo)
			}
		case 2:
			{
				todos, error := model.Read()

				if error != nil {
					fmt.Println(error)
				}

				for _, todo := range todos {
					fmt.Printf("-> %s", todo.Text)
				}
			}
		case 3:
			{
				fmt.Println("Bye!")
				os.Exit(0)
			}
		default:
			{
				fmt.Println("Invalid choice")
			}
		}
	}
}
