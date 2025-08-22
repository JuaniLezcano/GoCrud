package models

type Note struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Text      string `json:"text"`
	Priority  int    `json:"priority"`
	Completed bool   `json:"completed"`
}
