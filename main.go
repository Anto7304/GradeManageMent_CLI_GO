package main

import (
	"fmt"
	"managementsystem/handler"
	"managementsystem/service"
	"managementsystem/storage"
	"os"
)

func main() {
	//1.initialize storage

	store := storage.NewStorage("grade.json")

	if err := store.Load(); err != nil {
		fmt.Printf("Error loading data: %v", err)
		return
	}

	//2.initialize services
	studentService := service.NewStudentService(store)
	subjetService := service.NewSubjectService(store)
	gradeService := service.NewGradeService(store)

	//3.initialize hanlder
	studentHandler := handler.NewStudentHandler(studentService, subjetService, gradeService)
	gradeHandler := handler.NewGradeHandler(gradeService, subjetService, studentService)
	subjectHandler := handler.NewSubjectHandler(subjetService, gradeService)

	//to be configured
	reportHandler := handler.NewReportHandler(studentService, subjetService, gradeService)
	helpHandler := handler.NewHelpHandler()

	//4.check for commands

	if len(os.Args) < 2 {
		//helpHandler()
		return
	}

	//5.Route to handler
	command := os.Args[1]

	switch command {

	case "student":
		studentHandler.Handle(os.Args[2:])

	case "subject":
		subjectHandler.Handler(os.Args[2:])

	case "grade":
		gradeHandler.Handle(os.Args[2:])

	case "report":
		reportHandler.Handle(os.Args[2:])

	case "help":
		helpHandler.Handle()

	default:
		fmt.Printf(" Unknown command: %s\n", command)
		helpHandler.Handle()

	}

}
