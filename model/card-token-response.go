package model

type CardTokenResponse struct {
	PartyCode   string `json:"party_code"`
	ContextCode string `json:"context_code"`
	CardToken   string `json:"card_token"`
	UserID      string `json:"user_id"`
}
