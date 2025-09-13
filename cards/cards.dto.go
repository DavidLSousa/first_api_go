package cards

type AnswerStats struct {
	Correct int `json:"correct"`
	Wrong   int `json:"wrong"`
}

type DifficultyStats struct {
	Easy      int `json:"easy"`
	Medium    int `json:"medium"`
	Difficult int `json:"difficult"`
}

type TestResultDTO struct {
	Id         string          `json:"Id"`
	Answer     AnswerStats     `json:"Answer"`
	Difficulty DifficultyStats `json:"Difficulty"`
}

type CardDTO struct {
	Id              string        `json:"Id"`
	Quest           string        `json:"Quest"`
	Resp            string        `json:"Resp"`
	Category        string        `json:"Category"`
	IsAnswerVisible bool          `json:"IsAnswerVisible"`
	TestResult      TestResultDTO `json:"TestResult"`
}
