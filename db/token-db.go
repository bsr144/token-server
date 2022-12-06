package tokendb

import (
	"code.asaba.co.id/finpoint/lib/db"
	"code.asaba.co.id/mc/token/v2/model"
	"gorm.io/gorm"
)

type TokenDB struct {
	dbu       *db.DBUtil
	lastError error
}

var (
	def *TokenDB
)

func NewTokenDB() *TokenDB {
	dbu, _ := db.NewDBUtil()
	tokendb := &TokenDB{dbu: dbu}
	dbu.RegisterDefaultDBMigrateFunc(tokendb.MigrateDB)
	return tokendb
}

func (td *TokenDB) GetDB(dbname string) (*gorm.DB, error) {
	return td.dbu.GetDB(dbname)
}

func (td *TokenDB) GetDefaultDB() (*gorm.DB, error) {
	return td.dbu.GetDefaultDB()
}

func (td *TokenDB) MigrateDB(db *gorm.DB) error {
	err := db.AutoMigrate(&model.CardToken{})
	err = db.AutoMigrate(&model.CardTokenHist{})
	err = db.AutoMigrate(&model.Activity{})
	return err
}
