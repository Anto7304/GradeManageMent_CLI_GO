package model

type Grade struct {
	StudentID int     `json:"student_id"`
	SubjectID int     `json:"subject_id"`
	Score     float64 `json:"score"`
	MaxScore  float64 `json:"max_score"`
}
