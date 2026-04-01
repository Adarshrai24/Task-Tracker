package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func LoadTasks() ([]Task, error) {
	data, err := os.ReadFile("tasks.json")
	var tasks []Task

	if err != nil && !os.IsNotExist(err) {
		return tasks, err
	}
	if os.IsNotExist(err) {
		return tasks, nil
	}
	if len(data) == 0 {
		return tasks, nil
	}

	err = json.Unmarshal(data, &tasks)
	return tasks, err
}

func saveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile("tasks.json", data, 0644)
}

func addTask(tasks []Task, desc string) ([]Task, int) {
	max_id := 0

	for i := range tasks {
		if tasks[i].ID > max_id {
			max_id = tasks[i].ID
		}
	}

	new_id := max_id + 1
	NewTask := Task{
		new_id,
		desc,
		"Todo",
		time.Now(),
		time.Now(),
	}

	tasks = append(tasks, NewTask)
	return tasks, new_id
}

func updateTask(tasks []Task, idx int, desc string) []Task {
	for i := range tasks {
		if tasks[i].ID == idx {
			tasks[i].Description = desc
			tasks[i].UpdatedAt = time.Now()
			return tasks
		}
	}
	return tasks
}

func deleteTask(tasks []Task, idx int) []Task {
	for i := range tasks {
		if tasks[i].ID == idx {
			return append(tasks[:i], tasks[i+1:]...)
		}
	}
	return tasks
}

func markInProgress(tasks []Task, idx int) []Task {
	for i := range tasks {
		if tasks[i].ID == idx {
			tasks[i].Status = "in-progress"
			tasks[i].UpdatedAt = time.Now()
			return tasks
		}
	}
	return tasks
}

func markDone(tasks []Task, idx int) []Task {
	for i := range tasks {
		if tasks[i].ID == idx {
			tasks[i].Status = "done"
			tasks[i].UpdatedAt = time.Now()
			return tasks
		}
	}
	return tasks
}

func printList(tasks []Task, st string) {
	if st == "" {
		for i := range tasks {
			fmt.Println(tasks[i])
		}
	} else {
		for i := range tasks {
			if tasks[i].Status == st {
				fmt.Println(tasks[i])
			}
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("No command given")
		return
	}

	cmd := os.Args[1]
	tasks, err := LoadTasks()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	if cmd == "add" {
		if len(os.Args) < 3 {
			fmt.Println("No task given to add")
			return
		}
		desc := strings.Join(os.Args[2:], " ")
		new_tasks, new_id := addTask(tasks, desc)

		err = saveTasks(new_tasks)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println("Task added successfully ID:", new_id)

	} else if cmd == "update" {
		if len(os.Args) < 4 {
			fmt.Println("No task given to update")
			return
		}

		i, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Invalid ID")
			return
		}

		desc := strings.Join(os.Args[3:], " ")
		new_tasks := updateTask(tasks, i, desc)

		err = saveTasks(new_tasks)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println("Updated the task with id", i)

	} else if cmd == "delete" {
		if len(os.Args) < 3 {
			fmt.Println("Task id not provided")
			return
		}

		i, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Invalid ID")
			return
		}

		new_tasks := deleteTask(tasks, i)

		err = saveTasks(new_tasks)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println("Deleted the task with id", i)

	} else if cmd == "list" {
		if len(os.Args) < 3 {
			printList(tasks, "")
		} else {
			printList(tasks, os.Args[2])
		}

	} else if cmd == "mark-in-progress" {
		if len(os.Args) < 3 {
			fmt.Println("No task id provided")
			return
		}

		i, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Invalid ID")
			return
		}

		new_tasks := markInProgress(tasks, i)

		err = saveTasks(new_tasks)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println("Marked in-progress:", i)

	} else if cmd == "mark-done" {
		if len(os.Args) < 3 {
			fmt.Println("No task id provided")
			return
		}

		i, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Invalid ID")
			return
		}

		new_tasks := markDone(tasks, i)

		err = saveTasks(new_tasks)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println("Marked done:", i)

	} else {
		fmt.Println("Not a valid command")
	}
}
