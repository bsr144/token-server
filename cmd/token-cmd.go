package tokencmd

import (
	"code.asaba.co.id/finpoint/lib/args"
	. "code.asaba.co.id/finpoint/lib/builtin"
	secureclient "code.asaba.co.id/finpoint/lib/secure/client"
	tokenserver "code.asaba.co.id/mc/token/server"
)

func init() {
	secureclient.Init()
}

func Run() {
	tokenserver.Init()
	IsError(args.Run(), true)
}
