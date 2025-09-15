package cards

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetCards() ([]*CardDTO, error) {
	return s.repo.GetCards()
}

func (s *service) GetCardByID(id string) (*CardDTO, error) {
	return s.repo.GetCardByID(id)
}

func (s *service) CreateCard(card CardDTO) (*CardDTO, error) {
	return s.repo.CreateCard(card)
}

func (s *service) UpdateCard(card CardDTO) (*CardDTO, error) {
	return s.repo.UpdateCard(card)
}

func (s *service) UpdateManyCards(cards []CardDTO) ([]*CardDTO, error) {
	var updatedCards []*CardDTO
	for _, card := range cards {
		updated, err := s.repo.UpdateCard(card)
		if err != nil {
			return nil, err
		}
		updatedCards = append(updatedCards, updated)
	}
	return updatedCards, nil
}

func (s *service) DeleteCard(id string) error {
	return s.repo.DeleteCard(id)
}
