package handler

import "fmt"

// HelpHandler handles the help command
type HelpHandler struct{}

// NewHelpHandler creates a new help handler
func NewHelpHandler() *HelpHandler {
	return &HelpHandler{}
}

// Handle shows the help message
func (h *HelpHandler) Handle() {
	fmt.Printf(`
📚 GRADE MANAGEMENT SYSTEM

Commands:
  student add <name> <class>       Add a new student
  student list                     List all students
  student view <id>                View student details and grades
  student delete <id>              Delete a student

  subject add <name>               Add a new subject
  subject list                     List all subjects
  subject delete <id>              Delete a subject

  grade add <sid> <subid> <score> <max>  Add a grade
  grade list student <id>          List grades for a student
  grade delete <sid> <subid>       Delete a grade

  report student <id>              Generate student report
  report class <class>             Generate class report
  report subject <id>              Generate subject report

  help                             Show this help

Examples:
  grade student add "John Doe" "8A"
  grade subject add "Mathematics"
  grade grade add 1 1 85 100
  grade report student 1
  grade report class "8A"
  grade report subject 1
`)
}
