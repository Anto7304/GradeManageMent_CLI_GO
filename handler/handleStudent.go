package handler

import (
	"fmt"
	"managementsystem/service"
	"strconv"
	"strings"
)

type StudentHandler struct {
	studentService *service.StudentService
	subjectService *service.SubjetService
	gradeService   *service.GradeService
}

func NewStudentHandler(studentService *service.StudentService, subjectService *service.SubjetService, gradeService *service.GradeService) *StudentHandler {
	services := &StudentHandler{
		studentService: studentService,
		gradeService:   gradeService,
		subjectService: subjectService,
	}

	return services
}

//handle process student commands

func (h *StudentHandler) Handle(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: grade student <add|list|view|delete> [args]")
		return
	}

	subComand := args[0]
	switch subComand {

	case "add":
		h.handleAdd(args[1:])

	case "list":
		h.handleList()

	case "view":
		h.handleView(args[1:])

	case "delete":
		h.handleDelete(args[1:])

	default:
		fmt.Printf("Unknown student command: %s\n", subComand)

	}
}

func (h *StudentHandler) handleAdd(args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: grade student add <name> <class>")
		return
	}
	name := args[0]
	class := args[1]

	student, err := h.studentService.AddStudent(name, class)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Student added: %s (ID: %d Class: %s)", student.Name, student.ID, student.Name)
}

func (h *StudentHandler) handleList() {
	student := h.studentService.ListStudents()
	if len(student) == 0 {
		fmt.Println("No student found")
		return
	}

	fmt.Printf("\nSTUDENTS LIST: \n")

	for _, std := range student {
		fmt.Printf("%d %s (class:%s)\n", std.ID, std.Name, std.Class)
	}

	fmt.Printf(strings.Repeat("-", 50))
	fmt.Printf("Total: %d students\n", len(student))
}

func (h *StudentHandler) handleView(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: grade student view <id>")
		return
	}

	id, err := strconv.Atoi(args[0])

	if err != nil {
		fmt.Println("Invalid ID")
		return
	}

	student, err := h.studentService.GetStudent(id)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	fmt.Printf("\n  STUDENT: %s\n", student.Name)
	fmt.Printf("   ID: %d\n", student.ID)
	fmt.Printf("  Class: %s\n", student.Class)

	//show thri grades
	grade := h.gradeService.GetGradeByStudent(student.ID)

	if len(grade) == 0 {
		fmt.Println("  Grades: No grade recorded")
		return

	}
	fmt.Println("  Grades: ")

	for _, score := range grade {
		subject, _ := h.subjectService.GetSubject(score.StudentID)
		percentage := (score.Score / score.MaxScore) * 100
		fmt.Printf("    %s: %.1f (%s)\n", subject.Name, percentage, h.gradeService.GetLetterGrade(percentage))
	}

}

func (h *StudentHandler) handleDelete(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: grade student dalete <id>")
		return
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	err = h.studentService.DeleteStudent(id)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Student %d deleted\n", id)
}
