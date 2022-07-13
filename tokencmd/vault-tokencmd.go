package tokencmd

import (
	. "codes.asaba.co.id/finpoint/lib/builtin"

	"codes.asaba.co.id/finpoint/lib/args"
	"codes.asaba.co.id/mc/token/tokencl"
)

var (
	vaultCommand       *args.CmdLine
	vaultUnsealCommand *args.CmdLine
	vaultTokenCommand  *args.CmdLine
)

func init() {
	vaultCommand = args.NewCmdLine("vault", "Set encryption service information.")
	vaultUnsealCommand = args.NewSubCmdLine(vaultCommand, "unseal", "Unseal the vault service")
	vaultUnsealCommand.RunCommand = RunVaultUnsealCommand

	vaultTokenCommand = args.NewSubCmdLine(vaultCommand, "token", "Set token for vault service")
	vaultTokenCommand.RunCommand = RunVaultTokenCommand

}

func RunVaultUnsealCommand() error {
	var err error
	tokencl.Init()

	sealPassword := ""
	err = Input("vault seal password", &sealPassword, true, false)
	if !IsError(err) {
		err = tokencl.UnsealVaultService(sealPassword)
		IsError(err)
	}
	return err
}

func RunVaultTokenCommand() error {
	var err error
	tokencl.Init()

	userToken := ""
	err = Input("vault user token password", &userToken, true, false)
	adminToken := ""
	err = Input("vault admin token password", &adminToken, true, false)
	if !IsError(err) {
		err = tokencl.SetVaultToken(userToken, adminToken)
		IsError(err)
	}
	return err
}
