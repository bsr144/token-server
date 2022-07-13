package tokencmd

import (
	"os"
	"path"

	. "codes.asaba.co.id/finpoint/lib/builtin"
	"codes.asaba.co.id/finpoint/lib/config"
	"codes.asaba.co.id/finpoint/lib/db"
	"codes.asaba.co.id/finpoint/lib/vault"

	"codes.asaba.co.id/finpoint/lib/args"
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

	var err error
	sealPassword, userToken := "", ""
	dbName, dbHost, dbPort, dbUser, dbPassword, dbSSLMode, dbTimezone, configFile := "", "", "", "", "", "", "", ""

	err = Input("Seal password*", &sealPassword, true)
	if !vault.IsSealPasswordValid(sealPassword) {
		Error("Provided seal password is not valid!")
		return nil
	}

	vault.SetSealPassword(sealPassword, false)
	err = Input("User token*", &userToken, true)

	if userToken == "" {
		Error("User token is mandatory")
		return nil
	}

	vault.SetUserToken(userToken)

	err = Input("Database name: (token-db-name)*", &dbName, false)
	err = Input("Database host name: (localhost)", &dbHost, false)
	err = Input("Database port name: (5432)", &dbPort, false)
	err = Input("Database user name: (user)*", &dbUser, false)
	err = Input("Database user name: (password)*", &dbPassword, true)
	err = Input("Database SSL mode: (disable)", &dbSSLMode, false)
	err = Input("Database Timezone : (Asia/Jakarta)", &dbTimezone, false)
	err = Input("Config file name: (database.hcl)", &configFile, false)

	valid := dbName != "" && dbUser != "" && dbPassword != ""

	if !valid {
		Error("\nMandatory field (*) could not be empty, please try again.")
	} else {
		if dbHost == "" {
			dbHost = "localhost"
		}
		if dbPort == "" {
			dbPort = "5432"
		}
		if dbSSLMode == "" {
			dbSSLMode = "disable"
		}
		if dbTimezone == "" {
			dbTimezone = "Asia/Jakarta"
		}
		if configFile == "" {
			configFile = "database.hcl"
		}
		configDir := os.Getenv("CONFIG_DIR")
		filename := path.Join(configDir, configFile)
		config.SetValueByFilename(filename, "token-db-name", dbName, true)
		config.SetValueByFilename(filename, dbName+"-host", dbHost, true)
		config.SetValueByFilename(filename, dbName+"-port", dbPort, true)
		config.SetValueByFilename(filename, dbName+"-user", dbUser, true)
		vr := vault.EncryptString("configs", dbPassword)
		config.SetValueByFilename(filename, dbName+"-password", vr.Data.Ciphertext, true)
		config.SetValueByFilename(filename, dbName+"-sslmode", dbSSLMode, true)
		config.SetValueByFilename(filename, dbName+"-timezone", dbTimezone, true)
		config.SaveConfigFiles()
		db.ResetDB(dbName)
		err = db.InitDB(dbName)
		if err == nil {
			Info("Database connection setup is succesfull.")
		} else {
			Error(err.Error())
		}

	}

	return err
}
