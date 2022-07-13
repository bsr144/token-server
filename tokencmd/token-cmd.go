package tokencmd

import (
	"os"

	"codes.asaba.co.id/finpoint/lib/args"
	. "codes.asaba.co.id/finpoint/lib/builtin"
	"codes.asaba.co.id/finpoint/lib/cache"
	"codes.asaba.co.id/finpoint/lib/config"
	"codes.asaba.co.id/mc/token/tokenconfig"
)

func Run() {
	if isServerMode() {
		Debug("Setting server mode log file.")
		args.SetCmdFlagFromCI(tokenconfig.TOKEN_SERVER_LOG_FILE_CI, false, "The location and name of the log file for token service ")
	} else {
		Debug("Setting client mode log file.")
		args.SetCmdFlagFromCI(tokenconfig.TOKEN_CLIENT_LOG_FILE_CI, false, "The location and name of the log file for token service ")
	}
	LogFilename := args.GetCmdFlagValue(tokenconfig.TOKEN_LOG_FILE_CKEY)
	Debug("Getting and setting log file setup value: %s", LogFilename)
	SetLogFileName(LogFilename)
	config.SetConfigValue(tokenconfig.TOKEN_LOG_FILE_CKEY, LogFilename, false)

	ready, _ := cache.IsReady()
	if !ready {
		Error("Cache server is not reachable. Please check 'cache-address' config or start the cache server.")
		return
	} else {
		LogFilename := args.GetCmdFlagValue(tokenconfig.TOKEN_LOG_FILE_CKEY)
		Debug("Getting and setting log file setup value: %s", LogFilename)
		SetLogFileName(LogFilename)

		args.SetCmdFlagFromCI(tokenconfig.TOKEN_CERT_CONFIG_FILENAME_CI, true, "The certificate directory")
		args.SetCmdFlagFromCI(tokenconfig.CA_CERT_FILE_CI, true, "The CA certificate filename")
		args.SetCmdFlagFromCI(tokenconfig.CLIENT_CERT_FILE_CI, true, "The client certificate filename")
		args.SetCmdFlagFromCI(tokenconfig.CLIENT_KEY_FILE_CI, true, "The client certificate key")
		args.Run()
	}

}

func isServerMode() bool {
	serverMode := false
	arguments := os.Args
	if len(arguments) > 1 {
		serverMode = arguments[1] == "server"
	}
	return serverMode
}
