package form

import (
	"context"
	"time"
)

type Service struct {
	repo FormRepo
}

func NewService(repo FormRepo) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) CreateForm(ctx context.Context, userID string, params CreateFormCommand) error {
	return s.repo.CreateForm(ctx, userID, params)
}

func (s *Service) GetListForm(
	ctx context.Context,
	userID string,
	params GetListFormQueryParams,
) (GetListFormQuery, error) {
	var cursor FormCursor
	if params.Cursor == "" {
		// First page: max values
		cursor = FormCursor{
			CreatedAt: time.Now().UTC(), ID: "ffffffff-ffff-ffff-ffff-ffffffffffff"}
	} else {
		c, err := DecodeCursor(params.Cursor)
		if err != nil {
			return GetListFormQuery{}, err
		}
		cursor = c
	}

	res, err := s.repo.GetListForm(ctx, userID, params.Limit+1, cursor)
	if err != nil {
		return GetListFormQuery{}, err
	}

	listLen := (len(res))
	if listLen < 0 {
		listLen = 0
	}
	if listLen > params.Limit {
		listLen = params.Limit
	}
	list := res[:listLen]

	hasNextPage := len(res) > params.Limit

	var nextCursor string
	if hasNextPage {
		last := res[listLen-1]
		nc, _ := EncodeCursor(FormCursor{
			CreatedAt: last.CreatedAt.Time,
			ID:        last.ID.String(),
		})
		nextCursor = nc
	}
	pagination := Pagination{
		NextCursor:  nextCursor,
		HasNextPage: hasNextPage,
	}

	mappedList := make([]FormQueryObject, len(list))
	for i, form := range list {
		mappedList[i] = FormQueryObject{
			ID:          form.ID.String(),
			UserID:      form.UserID.String(),
			Title:       form.Title,
			Description: form.Description.String,
			CreatedAt:   form.CreatedAt.Time.String(),
		}
	}

	return GetListFormQuery{
		List:       mappedList,
		Pagination: pagination,
	}, nil
}
