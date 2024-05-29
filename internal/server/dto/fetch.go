package dto

type FetchQuery struct {
	Url string `form:"url" binding:"required"`
}
