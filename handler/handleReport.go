package handler

import (
	"fmt"
	"managementsystem/service"
	"strconv"
	"strings"
)

type ReportHandler struct {
	subjetservice  *service.SubjetService
	studentService *service.StudentService
	gradeService   *service.GradeService
}

func NewReportHandler(studentService *service.StudentService, subjetService *service.SubjetService, gradeService *service.GradeService) *ReportHandler {
	return &ReportHandler{
		studentService: studentService,
		subjetservice:  subjetService,
		gradeService:   gradeService,
	}

}

func (h *ReportHandler) Handle(args []string) {

	if len(args) == 0 {
		fmt.Println("Usage: garde report <student|class|subject> [args]")
		return
	}

	reportType := args[0]

	switch reportType {

	case "student":
		h.handleStudentReport(args[1:])

	case "class":
		h.handleClassReport(args[1:])

	case "subject":
		h.handleSubjectReport(args[1:])

	default:
		fmt.Printf("Unknown report type: %s", reportType)

	}

}

func (h *ReportHandler) handleStudentReport(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: grade report student <id>")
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
		return
	}

	grades := h.gradeService.GetGradeByStudent(id)

	if len(grades) == 0 {
		fmt.Printf("No grades for student %s\n", student.Name)
		return
	}

	fmt.Printf(strings.Repeat("=", 50))
	fmt.Printf("\n  STUDENT REPORT: %s\n", student.Name)
	fmt.Printf("  ClassL %s\n", student.Class)
	fmt.Printf(strings.Repeat("=", 50))
	fmt.Printf("\n%-15s %-10s %-10s %-8s\n", "Subject", "Score", "Max", "Grade")
	fmt.Printf(strings.Repeat("-", 50))

	totalPercentage := 0.00

	for _, grade := range grades {
		subject, _ := h.subjetservice.GetSubject(grade.SubjectID)
		percentage := (grade.Score / grade.MaxScore) * 100
		letter := h.gradeService.GetLetterGrade(percentage)

		fmt.Printf("\n%-15s %-10.2f %-10.2f %-8s\n", subject.Name, grade.Score, grade.MaxScore, letter)

		totalPercentage += percentage

	}

	fmt.Printf(strings.Repeat("_", 50))
	avg := totalPercentage / float64(len(grades))

	fmt.Printf("\nOveral Average: %.2f%% (%s)\n", avg, h.gradeService.GetLetterGrade(avg))

}

func (h *ReportHandler) handleSubjectReport(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: grade report subject <id>")
		return
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("Invalid subject ID")
		return
	}

	subject, err := h.subjetservice.GetSubject(id)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	grades := h.gradeService.GetGradeBySubject(id)

	if len(grades) == 0 {
		fmt.Printf("  No grades found for %s\n", subject.Name)
		return
	}

	fmt.Printf(strings.Repeat("=", 50))
	fmt.Printf("   SUBJECT REPORT: %s \n", subject.Name)
	fmt.Printf(strings.Repeat("=", 50))
	fmt.Printf("%-20s %-10s %-8s\n", "Student", "Score", "Grade")
	fmt.Printf(strings.Repeat("-", 50))

	totalScore := 0.00
	gradeDistributon := map[string]int{"A": 0, "B": 0, "c": 0, "D": 0, "F": 0}

	var topStudent string
	var topScore float64

	for _, grade := range grades {
		student, _ := h.studentService.GetStudent(grade.StudentID)
		percentage := (grade.Score / grade.MaxScore) * 100
		letter := h.gradeService.GetLetterGrade(percentage)
		totalScore += percentage
		gradeDistributon[letter]++

		if percentage > topScore {
			topScore = percentage
			topStudent = student.Name
		}

		fmt.Printf("%-20s %-10.2f %-8s\n", student.Name, percentage, letter)
	}

	fmt.Printf(strings.Repeat("-", 50))
	fmt.Printf("Subject Average: %.2f%%\n", totalScore/float64(len(grades)))
	fmt.Printf("Top Student: %s (%.2f%%)\n", topStudent, topScore)

	fmt.Println("\nGrade Distribution:")

	for grade, count := range gradeDistributon {
		if count > 0 {
			fmt.Printf("   %s: %d student(s)\n", grade, count)
		}
	}

	fmt.Printf(strings.Repeat("-", 50))

}

func (h *ReportHandler) handleClassReport(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: grade report class <id>")
		return
	}

	className := args[0]

	students := h.studentService.GetStudentByClass(className)

	if len(students) == 0 {
		fmt.Printf("No student found in class %s\n", className)
		return
	}

	fmt.Printf(strings.Repeat("=", 50))

	fmt.Printf("   CLASS REPORT: %s\n", className)
	fmt.Printf(strings.Repeat("=", 50))

	fmt.Printf("%-20s %-10s %-8s\n", "Student", "Average", "Grade")

	fmt.Printf(strings.Repeat("-", 50))

	totalAverage := 0.00

	gradeDistribution := map[string]int{"A": 0, "B": 0, "C": 0, "D": 0, "F": 0}

	var topStudent string
	var topAverage float64

	for _, student := range students {
		avg := h.gradeService.CalculateStudentAverage(student.ID)
		letter := h.gradeService.GetLetterGrade(avg)
		totalAverage += avg
		gradeDistribution[letter]++

		if avg > topAverage {
			topAverage = avg
			topStudent = student.Name
		}

		fmt.Printf("%-20s %-10.2f %-8s\n", student.Name, avg, letter)
	}

	fmt.Printf(strings.Repeat("-", 50))

	fmt.Printf("Class Average: %.1f%%\n", totalAverage/float64(len(students)))
	fmt.Printf("Top Student: %s (%.1f%%)\n", topStudent, topAverage)
	fmt.Println("\nGrade Distribution:")
	for grade, count := range gradeDistribution {
		if count > 0 {
			fmt.Printf("  %s: %d student(s)\n", grade, count)
		}
	}

	fmt.Printf(strings.Repeat("=", 50))

}
