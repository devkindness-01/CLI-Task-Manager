
CLI Task Manager
  A Command-Line based Task Manager built with Go. This application allows you to track tasks, update their completion details and store them locally in a JSON file.

Features
  -Add multiple tasks in one session.

  -All tasks are saved to task.json, so your data remains even after closing the program.

  -Case-Insensitive Search: Update tasks without worrying about exact casing.

  -List View: Quickly view all tasks and their current status in a numbered list.

File Structure
  -main.go

  -taskmanager.go: Contains the core logic, including JSON processing, task structures, and file I/O operations.

  -task.json: The database file where your tasks are stored in JSON format.


1. Adding Tasks
Type Add to start.

Enter the name of your task.

The system will keep asking for new tasks until you type done to return to the main menu.

2. Listing Tasks
Type List to display all tasks stored in the system.

Tasks will be displayed in the format: 1. Task Name : Status.

3. Updating a Task
Type Update to change the status of a task.

Enter the Name of the task you wish to change.

Enter the new status (e.g., "true", "false", or "in progress").

Data Format
Tasks are stored in task.json using the following structure:

JSON
{
 "name": "Task Name",
 "completed": "false"
}
