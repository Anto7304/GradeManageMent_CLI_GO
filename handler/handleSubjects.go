package handler

import (
	"fmt"
	"managementsystem/service"
	"strconv"
	"strings"
)

type SubjetHandler struct {
	subjetService *service.SubjetService
	gradeService  *service.GradeService
}

func NewSubjectHandler(subjetService *service.SubjetService, gradeService *service.GradeService) *SubjetHandler {
	handle := &SubjetHandler{
		subjetService: subjetService,
		gradeService:  gradeService,
	}

	return handle
}

func (h *SubjetHandler) Handler(args []string) {

	if len(args) == 0 {
		fmt.Println("Usage: grade subject <add|list|delete> [args]")
		return
	}

	subcommand := args[0]

	switch subcommand {

	case "add":
		h.handleAdd(args[1:])

	case "list":
		h.handleList()

	case "delete":
		h.handleDelete(args[1:])

	default:
		fmt.Printf("Unknown subject command: %s", subcommand)
		return

	}

}

func (h *SubjetHandler) handleAdd(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage:  grade subject add <name>")
		return
	}

	name := args[0]

	subject, err := h.subjetService.AddSubject(name)

	if err != nil {
		fmt.Printf("Error to add the subject: %v", err)
		return
	}

	fmt.Printf("Subject added: %s (ID: %d)\n", subject.Name, subject.ID)

}

func (h *SubjetHandler) handleList() {

	subjects := h.subjetService.List()

	if len(subjects) == 0 {
		fmt.Println("No ssubjects found")
		return
	}

	fmt.Printf("\n  SUBJECTS: \n")
	fmt.Printf(strings.Repeat("-", 50))

	for _, sbj := range subjects {
		grades := h.gradeService.GetGradeBySubject(sbj.ID)
		fmt.Printf("  %d:  %s (%d grades)\n", sbj.ID, sbj.Name, len(grades))

	}

	fmt.Printf(strings.Repeat("-", 50))

	fmt.Printf("Total: %d subjects", len(subjects))

}

func (h *SubjetHandler) handleDelete(args []string) {

	if len(args) < 1 {
		fmt.Println("Usage: grade subject dalete <id>")
		return
	}

	id, err := strconv.Atoi(args[0])

	if err != nil {
		fmt.Println("Invalid ID")
		return
	}

	err = h.subjetService.DeleteSubject(id)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Subject %d deleted\n", id)

}
