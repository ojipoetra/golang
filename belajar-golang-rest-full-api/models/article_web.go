package models

import "time"

type ArticleListResponse struct {
	HeaderResponse
	Data []ArticleResponse
}
type ArticleResponse struct {
	ID       int64
	Title    string
	Content  string
	CreateAt time.Time
	UpdateAt time.Time
}
type HeaderResponse struct {
	Code   int
	Status string
}
