package models

type BookNote struct {
	ID          uint   `json:"id" gorm:"primaryKey"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	Summary     string `json:"summary"`
	PageFrom    int    `json:"page_from"`
	PageTo      int    `json:"page_to"`
	Rate        int    `json:"rate"`
	Recommend   bool   `json:"recommend"`
	ProductLink string `json:"product_link"`
}
