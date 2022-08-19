package tokencmd

import (
	. "code.asaba.co.id/finpoint/lib/builtin"
	"code.asaba.co.id/finpoint/lib/config"
	"code.asaba.co.id/finpoint/lib/db"
	"code.asaba.co.id/finpoint/lib/vault"

	"code.asaba.co.id/finpoint/lib/args"
)

const (
	TOKEN_DB_NAME string = "token-db-name"
)

var (
	tokenSetCommand         *args.CmdLine
	tokenConfigCommand      *args.CmdLine
	tokenSetDBConfigCommand *args.CmdLine
)

func init() {
	tokenSetCommand = args.NewCmdLine("set", "Set token parameter")

	tokenConfigCommand = args.NewSubCmdLine(tokenSetCommand, "config", "Set token configuration file")
	tokenSetDBConfigCommand = args.NewSubCmdLine(tokenConfigCommand, "db", "Set token database configuration file")
	tokenSetDBConfigCommand.RunCommand = RunDBConfigCommand
}

func RunDBConfigCommand() error {
	dbname := config.GetConfigValue(TOKEN_DB_NAME).(string)
	var err error
	sealPassword, userToken := "", ""

	err = Input("Seal password*", &sealPassword, true)
	if !vault.IsSealPasswordValid(sealPassword, true) {
		Error("Provided seal password is not valid!")
		return nil
	}

	vault.SetSealPassword(sealPassword, false)
	err = Input("User token*", &userToken, true)
	if userToken == "" {
		Error("User token is mandatory")
		return nil
	}
	err = db.InitDB(dbname, db.FILE_DB_CONFIG_SOURCE)
	if err != nil {
		Error("Error while connecting to database, detail: %s", err.Error())
		return err
	} else {
		Info("Connection to database %s can be established", dbname)
	}
	return err
}
