package service

import (
	"fmt"
	"managementsystem/model"
	"managementsystem/storage"
)



type SubjetService struct{
	storage *storage.Storage
}

func NewSubjectService(s *storage.Storage) *SubjetService{
	return &SubjetService{
		storage: s,
	}
}

func (s *SubjetService) AddSubject(name string)(*model.Subject,error){
	if name == ""{
		return nil, fmt.Errorf("Subject cannot be empty")
	}

	data := s.storage.GetData()

	data.NextID.Subject++

	subject:= model.Subject{
		ID : data.NextID.Subject,
		Name: name,
	}

	data.Subjects = append(data.Subjects, subject)

	if err:= s.storage.Save();err != nil{
		return nil,fmt.Errorf("failed to save: %w",err)
	}

	return &subject,nil
}

func (s *SubjetService)List()[]model.Subject{
	return s.storage.GetData().Subjects
}


func (s *SubjetService)GetSubject(id int)(*model.Subject,error){
	data :=s.storage.GetData()


	for _, subject := range data.Subjects{
		if subject.ID == id {
			return  &subject,nil
		}
	}

	return  nil, fmt.Errorf("subject with ID %d not found",id)
}


func (s *SubjetService)DeleteSubject(id int) error{
	data := s.storage.GetData()

	found :=-1

	for i, subject := range data.Subjects{
		if subject.ID == id{
			found =i
			break
		}
	}

	data.Subjects = append(data.Subjects[:found],data.Subjects[found+1:]...)

	//delete all grades 
	var remainingGrades []model.Grade

	for _, grade := range data.Grades{
		if grade.SubjectID != id{
			remainingGrades = append(remainingGrades,grade)
		}
	}
	data.Grades=remainingGrades

	if err := s.storage.Save(); err  != nil{
		return fmt.Errorf("failed to delete subject with id %d",id)
	}

	return nil
}
