package task

type service struct {
	repo TaskRepository
}

func New(repo TaskRepository) *service {
	return &service{
		repo: repo,
	}
}
