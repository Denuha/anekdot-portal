package models

type Ankedot struct {
	Text     string `json:"text"`
	Likes    int    `json:"likes"`
	Dislikes int    `json:"dislikes"`
}
