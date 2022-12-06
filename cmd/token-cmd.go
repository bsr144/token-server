package tokencmd

import (
	"code.asaba.co.id/finpoint/lib/args"
	. "code.asaba.co.id/finpoint/lib/builtin"
	secureclient "code.asaba.co.id/finpoint/lib/secure/client"
	"code.asaba.co.id/finpoint/lib/version"
	tokenclient "code.asaba.co.id/mc/token/v2/client"
	tokenserver "code.asaba.co.id/mc/token/v2/server"
)

func Run() {
	secureclient.Init()
	version.Init()
	tokenclient.Init()
	tokenserver.Init()
	IsError(args.Run(), true)
}
