package cards

import "first_api/pkg/errors"

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

func (r *repository) GetCards() ([]*CardDTO, error) {
	cards := []*CardDTO{
		{
			Id:    "1",
			Quest: "What is a goroutine?",
			Resp:  "A goroutine is a lightweight thread managed by the Go runtime.",
		},
		{
			Id:    "2",
			Quest: "What is a channel?",
			Resp:  "A channel is a communication mechanism that allows goroutines to exchange data.",
		},
	}
	return cards, nil
}

func (r *repository) GetCardByID(id string) (*CardDTO, error) {
	if id != "1" {
		return nil, errors.New(404, "Card not found")
	}
	card := &CardDTO{
		Id:    id,
		Quest: "What is a goroutine?",
		Resp:  "A goroutine is a lightweight thread managed by the Go runtime.",
	}
	return card, nil
}

func (r *repository) CreateCard(card CardDTO) (*CardDTO, error) {
	return &card, nil
}

func (r *repository) UpdateCard(card CardDTO) (*CardDTO, error) {
	return &card, nil
}

func (r *repository) DeleteCard(id string) error {
	return nil
}
