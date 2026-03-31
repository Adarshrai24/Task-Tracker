package main 

import (
	"fmt"
	"os"
	"encoding/json"
	"time"
	"strconv"
)

type Task struct {
	ID int `json:"id"`
	Description string `json:"description"`
	Status string `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func LoadTasks() ([]Task, error) {
	data, err := os.ReadFile("tasks.json") 
	var tasks []Task
	if err != nil && !os.IsNotExist(err) {
		return tasks, err
	} else if os.IsNotExist(err) {
		return tasks, nil 
	} else {
		if len(data) == 0 {
			return tasks, nil
		}
		er := json.Unmarshal(data, &tasks)
		return tasks, er 
	}
} 

func addTask(tasks []Task, Description string) []Task {
	max_id := 0

	for i := range tasks {
		if (tasks[i].ID > max_id) {
			max_id = tasks[i].ID
		}
	}

	new_id := max_id + 1
	NewTask := Task{
		new_id, Description, "Todo", time.Now(), time.Now()
	}
	tasks = append(tasks, NewTask)
	return tasks
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("No command given")
		return
	}
	cmd := os.Args[2]
	if cmd == "add" {

	} else if cmd == "update" {

	} else if cmd == "delete" {
		
	} else if cmd == "list" {

	} else if cmd == "mark-in-progress" {

	} else if cmd == "mark-done" {

	} else {
		fmt.Println("Not a valid command")
		return
	}
}
