package model

//包含ID, Title, Content, ModelName, Score五个字段

type Prompt struct {
	ID        uint    `json:"id" gorm:"primaryKey;autoIncrement"`
	Content   string  `json:"content" gorm:"type:text"`
	Title     string  `json:"title" gorm:"type:varchar(255)"`
	ModelName string  `json:"model_name" gorm:"type:varchar(255)"`
	Score     float64 `json:"score" gorm:"type:float"`
}
