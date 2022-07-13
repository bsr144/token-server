package model

type CardTokenRequest struct {
	PartyCode   string `json:"party_code"`
	ContextCode string `json:"context_code"`
	CardURI     string `json:"card_uri"`
	UserID      string `json:"user_id"`
}
