package service

import (
	"fmt"
	"managementsystem/model"
	"managementsystem/storage"
)

type GradeService struct {
	storage *storage.Storage
}

func NewGradeService(s *storage.Storage) *GradeService {
	return &GradeService{
		storage: s,
	}
}

func (s *GradeService) AddGrade(studentID, subjectID int, score, maxScore float64) (*model.Grade, error) {
	data := s.storage.GetData()

	//verifies if student exist
	studentExists := false

	for _, student := range data.Students {
		if student.ID == studentID {
			studentExists = true
			break
		}
	}

	if !studentExists {
		return nil, fmt.Errorf("student with ID %d not found", studentID)
	}

	//verifies sunject exists

	subjectExists := false
	for _, subject := range data.Subjects {
		if subject.ID == subjectID {
			subjectExists = true
			break
		}
	}

	if !subjectExists {
		return nil, fmt.Errorf("suubject with ID %d not found", subjectID)
	}

	if score < 0 || score > maxScore {
		return nil, fmt.Errorf("score must be between 0 and %.2f", maxScore)
	}

	if maxScore <= 0 {
		return nil, fmt.Errorf("max score must be greater than 0")
	}

	//check for dupricate code

	for _, grade := range data.Grades {
		if grade.StudentID == studentID && grade.StudentID == subjectID {
			return nil, fmt.Errorf("student already have grades for this subject")
		}
	}

	data.NextID.Grade++
	grade := model.Grade{
		StudentID: studentID,
		SubjectID: subjectID,
		Score:     score,
		MaxScore:  maxScore,
	}

	data.Grades = append(data.Grades, grade)

	if err := s.storage.Save(); err != nil {
		return nil, fmt.Errorf("failed to save the file %w", err)
	}

	return &grade, nil

}

func (s *GradeService) GetGradeByStudent(studentID int) []model.Grade {
	data := s.storage.GetData()
	var result []model.Grade

	for _, grade := range data.Grades {
		if grade.StudentID == studentID {
			result = append(result, grade)
		}
	}
	return result
}

func (s *GradeService) GetGradeBySubject(subjectID int) []model.Grade {
	data := s.storage.GetData()

	var result []model.Grade

	for _, grade := range data.Grades {
		if grade.SubjectID == subjectID {
			result = append(result, grade)
		}
	}
	return result
}

func (s *GradeService) CalculateStudentAverage(studentID int) float64 {
	grades := s.GetGradeByStudent(studentID)

	if len(grades) == 0 {
		return 0
	}

	totalPercentage := 0.0

	for _, grade := range grades {
		percentage := (grade.Score / grade.MaxScore) * 100
		totalPercentage += percentage
	}

	return totalPercentage / float64(len(grades))

}

func (s *GradeService) GetLetterGrade(percentage float64) string {
	switch {
	case percentage >= 90 && percentage <= 100:
		return "A"

	case percentage >= 80:
		return "B"

	case percentage >= 70:
		return "C"

	case percentage >= 60:
		return "D"

	default:
		return "F"
	}
}

func (s GradeService) DeleteGrade(studentID, subjectID int) error {
	data := s.storage.GetData().Grades

	found := -1

	for i, grade := range data {
		if grade.StudentID == studentID && grade.SubjectID == subjectID {
			found = i
			break
		}

	}

	if found == -1 {
		return fmt.Errorf("grade not found for student %d and subject %d", studentID, subjectID)
	}

	data = append(data[:found], data[found+1:]...)

	if err := s.storage.Save(); err != nil {
		return fmt.Errorf("failed to delete grade %w,", err)
	}
	return nil
}
