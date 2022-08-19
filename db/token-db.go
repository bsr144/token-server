package tokendb

import (
	"code.asaba.co.id/finpoint/lib/args"
	"code.asaba.co.id/finpoint/lib/db"
	"code.asaba.co.id/mc/token/model"
	"gorm.io/gorm"
)

type TokenDB struct {
	dbname    string
	db        *gorm.DB
	dbu       *db.DBUtil
	migrated  bool
	lastError error
}

const (
	TOKEN_DB_NAME string = "token-db-name"
)

var (
	def *TokenDB
)

func NewTokenDB() *TokenDB {
	args.SetCmdFlagFromCI(TOKEN_DB_NAME_CI, false, "Token database name")
	dbname := args.GetCmdFlagValueFromCI(TOKEN_DB_NAME_CI)
	dbu, _ := db.NewDBUtil()
	return &TokenDB{dbname: dbname, dbu: dbu, migrated: false}
}

func (td *TokenDB) GetDB() (*gorm.DB, error) {
	var err error
	if td.db == nil {
		err = td.dbu.InitDB(td.dbname)
		if err == nil {
			td.db, err = td.dbu.GetDB(td.dbname)
		}
	}
	if !td.migrated {
		td.MigrateDB()
		td.migrated = true
	}
	return td.db, err
}

func (td *TokenDB) MigrateDB() {
	if td.db != nil {
		td.db.AutoMigrate(&model.CardToken{})
		td.db.AutoMigrate(&model.CardTokenHist{})
		td.db.AutoMigrate(&model.Activity{})
	}
}
