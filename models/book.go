package models

type Book struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	Description string `json:"description"`
	Photo       string `json:"photo"`
	PDF         string `json:"pdf"`
}
