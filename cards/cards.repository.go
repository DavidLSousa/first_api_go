package cards

import "first_api/pkg/errors"

// retorna slice de ponteiros e *AppError
func GetCardsRepository() ([]*CardDTO, *errors.AppError) {
	cards := []*CardDTO{
		{
			Id:              "1",
			Quest:           "What is a goroutine?",
			Resp:            "A goroutine is a lightweight thread managed by the Go runtime.",
			Category:        "Go",
			IsAnswerVisible: false,
			TestResult: TestResultDTO{
				Id: "1",
				Answer: AnswerStats{
					Correct: 10,
					Wrong:   2,
				},
				Difficulty: DifficultyStats{
					Easy:      5,
					Medium:    4,
					Difficult: 3,
				},
			},
		},
		{
			Id:              "2",
			Quest:           "What is a channel?",
			Resp:            "A channel is a communication mechanism that allows goroutines to exchange data.",
			Category:        "Go",
			IsAnswerVisible: false,
			TestResult: TestResultDTO{
				Id: "2",
				Answer: AnswerStats{
					Correct: 8,
					Wrong:   1,
				},
				Difficulty: DifficultyStats{
					Easy:      3,
					Medium:    5,
					Difficult: 1,
				},
			},
		},
	}

	// aqui, se tivesse erro de ORM:
	// return nil, errors.NewAppError(500, "Erro ao buscar cards")

	return cards, nil
}

func GetCardByIDRepository(id string) (*CardDTO, *errors.AppError) {
	card := &CardDTO{
		Id:              id,
		Quest:           "What is a goroutine?",
		Resp:            "A goroutine is a lightweight thread managed by the Go runtime.",
		Category:        "Go",
		IsAnswerVisible: false,
		TestResult: TestResultDTO{
			Id: "1",
			Answer: AnswerStats{
				Correct: 10,
				Wrong:   2,
			},
			Difficulty: DifficultyStats{
				Easy:      5,
				Medium:    4,
				Difficult: 3,
			},
		},
	}

	return card, nil
}

func CreateCardRepository(card CardDTO) (*CardDTO, *errors.AppError) {
	// simula criação
	return &card, nil
}

func UpdateCardRepository(card CardDTO) (*CardDTO, *errors.AppError) {
	// simula atualização
	return &card, nil
}

func DeleteCardRepository(id string) *errors.AppError {
	// simula exclusão
	return nil
}
