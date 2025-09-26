package form

import "time"

type CreateFormCommand struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type FormCursor struct {
	CreatedAt time.Time `json:"created_at"`
	ID        string    `json:"id"`
}

type GetListFormQueryParams struct {
	Cursor string `query:"cursor"`
	Limit  int    `query:"limit"`
}

type FormQueryObject struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
}

type Pagination struct {
	NextCursor  string `json:"next_cursor"`
	HasNextPage bool   `json:"has_next_page"`
}

type GetListFormQuery struct {
	List       []FormQueryObject `json:"list"`
	Pagination Pagination        `json:"pagination"`
}
