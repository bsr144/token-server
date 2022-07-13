package model

import (
	"time"
)

type CardToken struct {
	PartyCode               string `gorm:"primaryKey"`
	ContextCode             string `gorm:"primaryKey"`
	CardTokenValidationCode string `gorm:"primaryKey"`
	CardTokenCode           string `gorm:"uniqueIndex:card_token_pk"`
	CardTokenValue          string
	CreatedAt               time.Time
	CreatedBy               string
	UpdatedAt               time.Time
	UpdatedBy               string
}

func (CardToken) TableName() string {
	return "\"transaction\"." + "card_token"
}

type CardTokenHist struct {
	PartyCode               string
	ContextCode             string
	CardTokenValidationCode string
	CardTokenCode           string `gorm:"uniqueIndex:card_token_hist_pk"`
	CardTokenValue          string
	CreatedAt               time.Time
	CreatedBy               string
	UpdatedAt               time.Time
	UpdatedBy               string
	DeletedAt               time.Time
	DeletedBy               string
}

func (CardTokenHist) TableName() string {
	return "\"transaction\"." + "card_token_hist"
}

type Activity struct {
	ID           uint `gorm:"primary_key;AUTO_INCREMENT"`
	ActivityTime time.Time
	UserID       string
	Action       string
	Parameter    string
	Status       string
}

func (Activity) TableName() string {
	return "\"transaction\"." + "activity"
}
