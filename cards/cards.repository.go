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
			TestResult: TestResultDTO{Id: "1",
				Answer: AnswerStats{
					Correct: 10,
					Wrong:   2,
				},
				Difficulty: DifficultyStats{
					Easy:      5,
					Medium:    3,
					Difficult: 4,
				},
			},
		},
		{
			Id:    "2",
			Quest: "What is a channel?",
			Resp:  "A channel is a communication mechanism that allows goroutines to exchange data.",
			TestResult: TestResultDTO{
				Id: "2",
				Answer: AnswerStats{
					Correct: 8,
					Wrong:   1,
				},
				Difficulty: DifficultyStats{
					Easy:      4,
					Medium:    4,
					Difficult: 1,
				},
			},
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
		TestResult: TestResultDTO{Id: "1",
			Answer: AnswerStats{
				Correct: 10,
				Wrong:   2,
			},
			Difficulty: DifficultyStats{
				Easy:      5,
				Medium:    3,
				Difficult: 4,
			},
		},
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
