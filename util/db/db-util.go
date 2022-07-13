package dbutil

import (
	"log"

	. "codes.asaba.co.id/finpoint/lib/builtin"
	"codes.asaba.co.id/finpoint/lib/config"
	"codes.asaba.co.id/finpoint/lib/db"
	"codes.asaba.co.id/mc/token/model"
	"gorm.io/gorm"
)

type DBUtil struct {
	db        *gorm.DB
	lastError error
}

const (
	TOKEN_DB_NAME string = "token-db-name"
)

var (
	def *DBUtil
)

func NewDBUtil(db *gorm.DB) *DBUtil {
	return &DBUtil{db: db}
}

func init() {
}

func GetDB() (*gorm.DB, error) {
	return def.GetDB()
}

func (dbu *DBUtil) GetDB() (*gorm.DB, error) {
	return dbu.db, dbu.lastError
}

func InitDB() {
	if def == nil {
		def = NewDBUtil(nil)
		def.InitDB()
	}
	def.InitDB()
}

func (dbu *DBUtil) InitDB() {

	if dbu.db != nil {
		db, err := dbu.db.DB()
		if err == nil {
			err = db.Ping()
			if err != nil {
				dbu.lastError = err
				dbu.db = nil
			} else {
				dbu.lastError = nil
			}
		}
	}

	if dbu.db == nil {

		var dbc *gorm.DB
		dbname := config.GetConfigValue(TOKEN_DB_NAME).(string)
		log.Println("Initializing database", dbname)
		err := db.InitDB(dbname)
		if err == nil {
			dbc, err = db.GetDB(dbname)
			if err != nil {
				dbu.db = nil
				log.Println("Unable to get database connection, reasons: \n", err.Error())
			} else {
				dbu.db = dbc
				dbu.MigrateDB()
				log.Println("Database", dbname, "initialized.")
			}
		} else {
			dbu.lastError = err
			Error("Cannot initialize database", err.Error())
		}
	}
}

func (dbu *DBUtil) MigrateDB() {
	if dbu.db != nil {
		dbu.db.AutoMigrate(&model.CardToken{})
		dbu.db.AutoMigrate(&model.CardTokenHist{})
		dbu.db.AutoMigrate(&model.Activity{})
	}
}
