package handler

import (
	"fmt"
	"managementsystem/service"
	"strconv"
	"strings"
)

type GradeHandler struct {
	gradeService   *service.GradeService
	subjetService  *service.SubjetService
	studentService *service.StudentService
}

func NewGradeHandler(gradeService *service.GradeService, subjetService *service.SubjetService, studentService *service.StudentService) *GradeHandler {
	handle := &GradeHandler{
		gradeService:   gradeService,
		subjetService:  subjetService,
		studentService: studentService,
	}

	return handle
}

func (h *GradeHandler) Handle(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: grade grade <add|list|delete> [args]")
		return
	}

	subcommand := args[0]

	switch subcommand {
	case "add":
		h.handleAdd(args[1:])

	case "list":
		h.handleList(args[1:])

	case "delete":
		h.handleDelete(args[1:])

	default:
		fmt.Printf("Unknown Comand: %s", subcommand)

	}
}

//helper handle fuunctions

func (h *GradeHandler) handleAdd(args []string) {

	if len(args) < 4 {
		fmt.Println("Usage: grade grade add <student_id> <subject_id> <score> <max_score>")
		return
	}

	studentID, err := strconv.Atoi(args[0])

	if err != nil {
		fmt.Println("Invalid Student Id")
		return
	}

	subjectID, err := strconv.Atoi(args[1])

	if err != nil {
		fmt.Println("Invalid Subject Id")
		return
	}

	score, err := strconv.ParseFloat(args[2], 64)
	if err != nil {
		fmt.Println("Invalid Scores")
		return
	}

	maxScore, err := strconv.ParseFloat(args[3], 64)
	if err != nil {
		fmt.Println("Invalid Max score")
		return
	}

	grade, err := h.gradeService.AddGrade(studentID, subjectID, score, maxScore)

	if err != nil {
		fmt.Printf("Error : %v\n", err)
		return
	}

	percentage := (grade.Score / grade.MaxScore) * 100

	letter := h.gradeService.GetLetterGrade(percentage)
	fmt.Printf("Grade added: %.2f%% (%s)\n", percentage, letter)

}

func (h *GradeHandler) handleList(args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: grade grade list student <id>")
		return
	}

	if args[0] != "student" {
		fmt.Println("Usage grade grade list student <id>")
		return
	}

	id, err := strconv.Atoi(args[1])

	if err != nil {
		fmt.Println("Invalid Student ID")
		return
	}

	student, err := h.studentService.GetStudent(id)

	if err != nil {
		fmt.Printf("Error : %v\n", err)
		return
	}

	grades := h.gradeService.GetGradeByStudent(id)

	if len(grades) == 0 {
		fmt.Printf("No grades found for %s", student.Name)
		return
	}

	fmt.Printf("\n  Grades for %s:\n", student.Name)
	fmt.Printf(strings.Repeat("-", 50))
	fmt.Printf("%-15s %-10s %-10s %-8s\n", "Subject", "Score", "Max", "Grade")

	fmt.Printf(strings.Repeat("-", 50))

	totalPercentage := 0.00
	for _, grade := range grades {
		subject, _ := h.subjetService.GetSubject(grade.SubjectID)
		percentage := (grade.Score / grade.MaxScore) * 100
		letter := h.gradeService.GetLetterGrade(percentage)
		fmt.Printf("%-15s %-10.1f %-10.1f %-8s\n", subject.Name, grade.Score, grade.MaxScore, letter)

		totalPercentage += percentage
	}

	fmt.Printf(strings.Repeat("-", 50))
	avg := totalPercentage / float64(len(grades))

	fmt.Printf("Average: %.2f%% (%s)\n", avg, h.gradeService.GetLetterGrade(avg))

}

func (h *GradeHandler) handleDelete(args []string) {
	if len(args) < 2 {
		fmt.Println("Usage :grade grade delete <student_id> <subject_id>")
		return
	}

	studentID, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("Invalid student ID")
		return
	}

	subjectID, err := strconv.Atoi(args[1])

	if err != nil {
		fmt.Println("Invalid subject ID")
		return

	}

	err = h.gradeService.DeleteGrade(studentID, subjectID)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Grade deleted for student %d, subject %d \n", studentID, subjectID)

}
