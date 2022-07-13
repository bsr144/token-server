package tokencmd

import (
	"codes.asaba.co.id/finpoint/lib/args"
	. "codes.asaba.co.id/finpoint/lib/builtin"
	"codes.asaba.co.id/mc/token/constant"
)

var (
	versionCommand *args.CmdLine
)

func init() {
	versionCommand = args.NewCmdLine("version", "Get app version information")
	versionCommand.RunCommand = RunVersionCommand
}

func RunVersionCommand() error {
	Info("%s Version %s ", constant.TOKEN_APP_NAME, constant.TOKEN_APP_VERSION)
	return nil
}
