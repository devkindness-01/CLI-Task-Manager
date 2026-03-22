package main

import (
	"flag"
	"strings"
)

func main() {

	createtask := flag.NewFlagSet("create-task", flag.ExitOnError)
	var taskname string
	createtask.StringVar(&taskname, "taskname", "taskname", "Enter Task Name")
	var completed string
	createtask.StringVar(&completed, "completed", "false", "Enter true if you've completed the task and false if not")
	createtask.Parse()
	var completed_bool bool
	completed_lower := strings.ToLower(completed)
	if completed_lower == "true" {
		completed_bool = true
	} else {
		completed_bool = false
	}
	AddTask(taskname, completed_bool)
}
