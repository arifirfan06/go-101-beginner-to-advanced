package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"example.com/note/note"
	"example.com/note/todo"
)

type saver interface {
	Save() error
}

type outputtable interface {
	saver
	Display()
}

func main() {
	printSomething(1)
	printSomething("Hello")
	title, content := getNoteData()
	todoText := getUserInput("Todo text")
	userNote, err := note.New(title, content)
	todo, err := todo.New(todoText)
	if err != nil {
		fmt.Println(err)
		return
	}
	err = outputData(todo)
	if err != nil {
		return
	}

	err = outputData(userNote)
	if err != nil {
		return
	}
}

func printSomething(value interface{}) { // any is also okay
	intVal, ok := value.(int)
	if ok {
		fmt.Println("integer:", intVal)
	}
	floatVal, ok := value.(float64)
	if ok {
		fmt.Println("Float:", floatVal)
	}
	strVal, ok := value.(string)
	if ok {
		fmt.Println("String:", strVal)
	}
	// switch value.(type) {
	// case int:
	// 	fmt.Println("integer:", value)
	// case string:
	// 	fmt.Println("String:", value)
	// }
	// fmt.Println(value)
}

func outputData(data outputtable) error {
	data.Display()
	return saveData(data)
}

//	func getTodoData() string {
//		return getUserInput()
//	}
func saveData(data saver) error {
	err := data.Save()

	if err != nil {
		fmt.Println("Saving the todo failed.")
		return err
	}

	fmt.Println("Saving the todo succeeded!")
	return nil
}

func getNoteData() (string, string) {
	title := getUserInput("Note title:")
	content := getUserInput("Note content:")

	return title, content
}

func getUserInput(prompt string) string {
	fmt.Printf("%v ", prompt)

	reader := bufio.NewReader(os.Stdin)

	text, err := reader.ReadString('\n')

	if err != nil {
		return ""
	}

	text = strings.TrimSuffix(text, "\n")
	text = strings.TrimSuffix(text, "\r")

	return text
}
