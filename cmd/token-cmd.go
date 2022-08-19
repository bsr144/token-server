package tokencmd

import (
	"code.asaba.co.id/finpoint/lib/args"
	secureclient "code.asaba.co.id/finpoint/lib/secure/client"
	"code.asaba.co.id/finpoint/lib/version"
	tokenserver "code.asaba.co.id/mc/token/server"
)

func init() {
	secureclient.Init()
	version.SetAppCodeAndDesc("token", "Token Service")
}

func Run() {
	tokenserver.Init()
	args.Run()
}
