package tokencmd

import (
	"fmt"

	"code.asaba.co.id/finpoint/lib/args"
	. "code.asaba.co.id/finpoint/lib/builtin"
	"code.asaba.co.id/mc/token/constant"
)

var (
	versionCommand *args.CmdLine
)

func init() {
	versionCommand = args.NewCmdLine("version", "Get app version information")
	versionCommand.SetCmdFlag("number-only", false, "false", "Show version number only")
	versionCommand.RunCommand = RunVersionCommand
}

func RunVersionCommand() error {
	numberOnly := args.GetCmdFlagValue("number-only")
	if numberOnly == "false" {
		Info("%s Version %s ", constant.TOKEN_APP_NAME, constant.TOKEN_APP_VERSION)
	} else {
		fmt.Print(constant.TOKEN_APP_VERSION)
	}
	return nil
}
