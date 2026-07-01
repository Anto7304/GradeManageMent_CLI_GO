package service

import (
	"fmt"
	"managementsystem/model"
	"managementsystem/storage"
)

//funtioni have here are : add,list,view,delete

//student services handle all student related operatuions

type StudentService struct {
	storage *storage.Storage
}

func NewStudentService(s *storage.Storage) *StudentService {
	return &StudentService{
		storage: s,
	}
}

func (s *StudentService) AddStudent(name, class string) (*model.Student, error) {
	if name == "" {
		return nil, fmt.Errorf("student name cannot be empty")
	}

	if class == "" {
		return nil, fmt.Errorf("class cannot be empty")
	}

	data := s.storage.GetData()

	data.NextID.Student++

	student := model.Student{
		ID:    data.NextID.Student,
		Name:  name,
		Class: class,
	}

	data.Students = append(data.Students, student)

	if err := s.storage.Save(); err != nil {
		return nil, fmt.Errorf("failed to save: %w", err)
	}

	return &student, nil
}

//list student

func (s *StudentService) ListStudents() []model.Student {
	return s.storage.GetData().Students
}

//get student by class returns student in specific class

func (s *StudentService) GetStudentByClass(class string) []model.Student {
	data := s.storage.GetData()

	var result []model.Student

	for _, student := range data.Students {
		if student.Class == class {
			result = append(result, student)
		}
	}
	return result
}

func (s *StudentService) GetStudent(id int) (*model.Student, error) {
	data := s.storage.GetData()

	for _, student := range data.Students {
		if student.ID == id {
			return &student, nil
		}
	}
	return nil, fmt.Errorf("student with ID %d not found", id)
}

//delete stuudent by id and their grades

func (s *StudentService) DeleteStudent(id int) error {
	data := s.storage.GetData()

	//find the student
	found := -1
	for i, student := range data.Students {
		if student.ID == id {
			found = i
			break
		}
	}

	if found == -1 {
		return fmt.Errorf("student with Id %d not found", id)
	}

	data.Students = append(data.Students[:found], data.Students[found+1:]...)

	//delet grades
	var remainingGrades []model.Grade

	for _, grade := range data.Grades {
		if grade.StudentID != id {
			remainingGrades = append(remainingGrades, grade)
		}

	}

	data.Grades = remainingGrades

	if err := s.storage.Save(); err != nil {
		return fmt.Errorf("failed to delete student: %w", err)
	}
	return nil
}
