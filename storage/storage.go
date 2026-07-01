package storage

import (
	"encoding/json"
	"fmt"
	"managementsystem/model"
	"os"
)

//this file is resposible for saving the data to file and loading itback when the program satrts
//we store all data here

type Data struct {
	Students []model.Student `json:"student"`
	Subjects []model.Subject `json:"subject"`
	Grades   []model.Grade   `json:"grade"`
	NextID   struct {
		Student int `json:"student"`
		Subject int `json:"subject"`
		Grade   int `json:"grade"`
	} `json:"next_id"`
}

type Storage struct {
	filename string
	data     *Data
}

func NewStorage(filename string) *Storage {
	return &Storage{
		filename: filename,
		data:     NewData(),
	}
}

func (s *Storage) Save() error {
	//convert data to json to be human readable
	data, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return fmt.Errorf("Failed to marshal data: %w", err)
	}

	//write the data into a file
	err = os.WriteFile(s.filename, data, 0644)
	if err != nil {
		return fmt.Errorf("Failed to write data on the file %s due to: %w", s.filename, err)
	}

	//return success
	return nil

}

func (s *Storage) Load() error {
	//1.try to read the file
	//reading the file that does not exist return an error

	jsonData, err := os.ReadFile(s.filename)
	if err != nil {
		//check if the file exist
		if os.IsNotExist(err) {
			// 2.no file write new data
			s.data = NewData()
			return nil
		}
		return fmt.Errorf("failed to read the file")
	}

	//3. Create an empty data struct
	var data Data

	//convert json data back to struct

	err = json.Unmarshal(jsonData, &data)
	if err != nil {
		return fmt.Errorf("failed to unmarshal data: %w", err)
	}

	//5.return loaded data addres, and nil err if succees

	s.data = &data
	return nil

}

// get data returns the underlying data
func (s *Storage) GetData() *Data {
	return s.data
}

// newData() creates a new Data structure with default values
func NewData() *Data {
	data := &Data{
		Students: []model.Student{}, //empty slices
		Subjects: []model.Subject{},
		Grades:   []model.Grade{},
	}
	//NextID values default to 0 {which means starts from 1}
	return data

}
