package response

type CreateAnswerCommand struct {
	ResponseID string `json:"response_id"`
	FieldID    string `json:"field_id"`
	Answer     string `json:"answer"`
}
