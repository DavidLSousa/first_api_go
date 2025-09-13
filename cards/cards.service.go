package cards

import "first_api/pkg/errors"

func GetCardsService() ([]*CardDTO, *errors.AppError) {
	cards, err := GetCardsRepository()
	if err != nil {
		return nil, err
	}
	return cards, nil
}

func GetCardByIDService(id string) (*CardDTO, *errors.AppError) {
	card, err := GetCardByIDRepository(id)
	if err != nil {
		return nil, err
	}
	return card, nil
}

func CreateCardService(card CardDTO) (*CardDTO, *errors.AppError) {
	newCard, err := CreateCardRepository(card)
	if err != nil {
		return nil, err
	}
	return newCard, nil
}

func UpdateCardService(card CardDTO) (*CardDTO, *errors.AppError) {
	updatedCard, err := UpdateCardRepository(card)
	if err != nil {
		return nil, err
	}
	return updatedCard, nil
}

func UpdateManyCardService(cards []CardDTO) ([]*CardDTO, *errors.AppError) {
	var updatedCards []*CardDTO
	for _, card := range cards {
		updatedCard, err := UpdateCardRepository(card)
		if err != nil {
			return nil, err
		}
		updatedCards = append(updatedCards, updatedCard)
	}
	return updatedCards, nil
}

func DeleteCardService(id string) *errors.AppError {
	err := DeleteCardRepository(id)
	if err != nil {
		return err
	}
	return nil
}
