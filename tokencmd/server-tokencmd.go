package tokencmd

import (
	. "codes.asaba.co.id/finpoint/lib/builtin"

	"codes.asaba.co.id/finpoint/lib/args"
	"codes.asaba.co.id/finpoint/lib/config"
	"codes.asaba.co.id/mc/token/constant"
	"codes.asaba.co.id/mc/token/controller"
	"codes.asaba.co.id/mc/token/tokenconfig"
)

var (
	mc            *controller.MainContoller
	serverCommand *args.CmdLine
)

func init() {
	serverCommand = args.NewCmdLine("server", "Start token service")
	serverCommand.SetCmdFlagFromCI(tokenconfig.TOKEN_CONFIG_DIR_CI, true, "The name of the config file for token service ")
	serverCommand.SetCmdFlagFromCI(tokenconfig.TOKEN_SECURE_CI, false, "Whether to use secure protocol (https) for communication")

	serverCommand.RunCommand = RunServerCommand
}

func RunServerCommand() error {
	configDirLocation := args.GetCmdFlagValue(tokenconfig.TOKEN_CONFIG_DIR_CKEY)

	Info("Tokenization App Service %s", constant.TOKEN_APP_VERSION)
	files := config.GetConfigFiles()
	Debug("Token Service is configured using config file in directory: %s %v \n", configDirLocation, files)

	// Info("############## getting vault-address: %s", config.GetConfigValue("vault-address"))
	mc := controller.NewMainController()
	mc.RegisterHandler()
	mc.Start()

	return nil
}
