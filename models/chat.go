package models

type ChatRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

type ChatResponse struct {
	Model    string `json:"model"`
	Response string `json:"response"`
}
