package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
	todos := Todos{}
	storage := NewStorage[Todos]("todos.json")
	storage.Load(&todos)
	cmdFlags := NewCmdFlags()
	cmdFlags.Execute(&todos)
	todos.print()
	storage.Save(todos)
}