package dto

type QueryWithPaginationDto struct {
	Page         int    `form:"page" binding:"min=1"`
	Limit        int    `form:"limit" binding:"min=1,max=100"`
	SearchParams string `form:"searchParams" binding:"omitempty,max=100"`
}
