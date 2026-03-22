package main

import (
	"encoding/json"
	"log"
	"os"
)

type Task struct {
	name      string `json:"name"`
	completed bool   `json:"done"`
}

func AddTask(name string, completed bool) {
	tasktoadd := Task{name: name, completed: completed}
	if tasktoadd.name != "taskname" {
		z, error := json.MarshalIndent(tasktoadd, " ", "\t")
		if error != nil {
			log.Fatalln(error)
		}

		taskfile, err := os.Open("task.json")

		if err != nil {
			log.Fatalln(error)
		} else {
			_, err2 := taskfile.Write(z)
			if err2 != nil {
				log.Fatalln(err2)
			}
		}
		defer taskfile.Close()
	} else {
		log.Fatalln("Input Task Name..\n Cannot Use default")
	}

}
