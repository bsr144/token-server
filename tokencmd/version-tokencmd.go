package tokencmd

import (
	"code.asaba.co.id/finpoint/lib/args"
	. "code.asaba.co.id/finpoint/lib/builtin"
	"code.asaba.co.id/mc/token/constant"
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
