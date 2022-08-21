package main

import (
	"code.asaba.co.id/finpoint/lib/version"
	tokencmd "code.asaba.co.id/mc/token/cmd"
)

func main() {
	version.SetAppCodeAndDesc("token", "Token Service")
	tokencmd.Run()
}
