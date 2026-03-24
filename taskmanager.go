package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
)

type Task struct {
	Name      string `json:"name"`
	Completed string `json:"completed"`
}

func (u *Task) UpdateCompleted(updatecompleted string) {
	u.Completed = updatecompleted
}

var tasklist []Task

func AddTask(name string, completed string) {
	z := &tasklist
	*z = append(*z, Task{name, completed})
	fmt.Println("Task added !")
	AddTaskList(*z)
}

func AddTaskList(tasks []Task) {
	tasksJson, err := json.MarshalIndent(tasks, " ", "\t")
	if err != nil {
		log.Fatal(err)
	} else {
		/* file, error := os.OpenFile("task.json", os.O_WRONLY, 0664)
		if error != nil {
			log.Fatal(error)
		} else { */
		error := os.WriteFile("task.json", tasksJson, 0644)
		if error != nil {
			log.Fatal(error)
		}
	}
}

func ListTask() {
	var v []Task
	z := &v
	file, error := os.ReadFile("task.json")
	if error != nil {
		log.Fatal(error)
	} else {
		error := json.Unmarshal(file, z)
		if error != nil {
			log.Fatal(error)
		} else {
			for n, eachdata := range v {
				fmt.Printf("%v. %v : %v\n", n+1, eachdata.Name, eachdata.Completed)
			}
		}
	}
}

func UpdateTask(name string, updatecompleted string) {
	var AllTasks []Task
	var UpdatedTask []Task
	s := &UpdatedTask
	u := &AllTasks
	filecontent, error := os.ReadFile("task.json")
	if error != nil {
		log.Fatal(error)
	} else {
		error := json.Unmarshal(filecontent, u)
		if error != nil {
			log.Fatal(error)
		} else {
			for i, eachtask := range AllTasks {
				if strings.EqualFold(eachtask.Name, name) {
					AllTasks[i].UpdateCompleted(updatecompleted)
					*s = append(*s, eachtask)

				}
			}
			if UpdatedTask == nil {
				fmt.Println("No Task of that name Found..")
			} else {
				fmt.Println("Task Updated")
			}
			AddTaskList(AllTasks)
		}
	}

}
