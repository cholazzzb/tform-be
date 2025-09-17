package response

type Service struct {
	repo ResponseRepo
}

func NewService(repo ResponseRepo) *Service {
	return &Service{
		repo: repo,
	}
}
