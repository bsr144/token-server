package model

type EncryptConfigResponseRequest struct {
	PlainText  string `json:"plain_text"`
	Ciphertext string `json:"chiper_text"`
}
