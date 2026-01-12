package util

import "fmt"

// Receives a parameter of type 'helper' interface
// Contract is the argument object has to implement both Display() and Save() method attached to their struct type
func SaveData(data helper) error {
	data.Display()

	error := data.Save()

	if error != nil {
		fmt.Println(error)
	}

	fmt.Println("Todo saved successfully")
	return nil
}
