package main

type ModelService struct {
	Repo *ModelRepository
}

func NewModelService(repo *ModelRepository) *ModelService {
	return &ModelService{Repo: repo}
}

func (s *ModelService) GetAllModels() ([]Model, error) {
	return s.Repo.GetAllModels()
}

func (s *ModelService) GetModelByID(id int) (*Model, error) {
	return s.Repo.GetModelByID(id)
}

func (s *ModelService) GetModelsByCategory(category string) ([]Model, error) {
	return s.Repo.GetModelsByCategory(category)
}
