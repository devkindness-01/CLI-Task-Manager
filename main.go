package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func UserInput() {
	z := bufio.NewReader(os.Stdin)
	fmt.Print("Enter 'Add' or 'List' or 'Update'")
	f, error := z.ReadString('\n')
	if error != nil {
		log.Fatal(error)
	} else {
		formattedinput := strings.TrimSpace(f)
		if strings.ToLower(formattedinput) == "add" {
			Add()
		} else if strings.ToLower(formattedinput) == "list" {
			ListTask()
		} else if strings.ToLower(formattedinput) == "update" {
			updates := bufio.NewReader(os.Stdin)
			fmt.Print("Enter Name of Task to be Updated:")
			updatesname, error := updates.ReadString('\n')
			if error != nil {
				log.Fatal(error)
			} else {
				formattedupdatesname := strings.ToLower(strings.TrimSpace(updatesname))
				newreader := bufio.NewReader(os.Stdin)
				fmt.Print("Enter Completed Value to be edited to:")
				updatevalue, error := newreader.ReadString('\n')
				if error != nil {
					log.Fatal(error)
				} else {
					formattedupdatevalue := strings.ToLower(strings.TrimSpace(updatevalue))
					UpdateTask(formattedupdatesname, formattedupdatevalue)
				}

			}
		}
	}

}

func Add() {
	for {
		z := bufio.NewReader(os.Stdin)
		fmt.Println("Enter Task Name:")
		name, error := z.ReadString('\n')
		formattedname := strings.TrimSpace(name)
		if error != nil {
			log.Fatal(error)
		} else {
			if strings.ToLower(formattedname) != "done" {
				AddTask(formattedname, "False")
			} else {
				break
			}
		}

	}
}
func main() {
	UserInput()
}
