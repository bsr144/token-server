package tokencmd

import (
	. "codes.asaba.co.id/finpoint/lib/builtin"

	"codes.asaba.co.id/finpoint/lib/args"
	"codes.asaba.co.id/mc/token/tokencl"
	"codes.asaba.co.id/mc/token/tokenconfig"
)

var (
	serviceCommand  *args.CmdLine
	statusCommand   *args.CmdLine
	unsealCommand   *args.CmdLine
	shutdownCommand *args.CmdLine
)

func init() {
	serviceCommand = args.NewCmdLine("service", "Get the status or shutdown token service information")

	statusCommand = args.NewSubCmdLine(serviceCommand, "status", "Get the status  service information")
	statusCommand.SetCmdFlagFromCI(tokenconfig.TOKEN_SERVER_ADDRESS_CI, true, "Set the url address of token service")
	statusCommand.RunCommand = RunServiceStatusCommand

	unsealCommand = args.NewSubCmdLine(serviceCommand, "unseal", "Unseal the token service")
	unsealCommand.SetCmdFlagFromCI(tokenconfig.TOKEN_SERVER_ADDRESS_CI, true, "Set the url address of token service")
	unsealCommand.RunCommand = RunServiceUnsealCommand

	shutdownCommand := args.NewSubCmdLine(serviceCommand, "shutdown", "Shutdown token service")
	shutdownCommand.RunCommand = RunServiceShutdownCommand

}

func NewStatusServiceCommand() *args.CmdLine {
	return statusCommand
}

func RunServiceStatusCommand() error {
	tokencl.Init()
	err := tokencl.GetTokenServiceStatus()
	if IsError(err) {
		Info("Token service is not available. Please make sure that token server is started.")
		Error(err.Error())
	}
	return err
}

func RunServiceUnsealCommand() error {
	var err error
	tokencl.Init()

	sealPassword := ""
	err = Input("seal password", &sealPassword, true, false)
	if !IsError(err) {
		err = tokencl.UnsealTokenService(sealPassword)
		IsError(err)
	}
	return err
}

func RunServiceShutdownCommand() error {
	Info("Shutting down token service status..\n")
	return nil
}
