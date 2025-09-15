package cards

type Service interface {
	GetCards() ([]*CardDTO, error)
	GetCardByID(id string) (*CardDTO, error)
	CreateCard(card CardDTO) (*CardDTO, error)
	UpdateCard(card CardDTO) (*CardDTO, error)
	UpdateManyCards(cards []CardDTO) ([]*CardDTO, error)
	DeleteCard(id string) error
}

type Repository interface {
	GetCards() ([]*CardDTO, error)
	GetCardByID(id string) (*CardDTO, error)
	CreateCard(card CardDTO) (*CardDTO, error)
	UpdateCard(card CardDTO) (*CardDTO, error)
	DeleteCard(id string) error
}
