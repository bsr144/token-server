package main

import (
	"code.asaba.co.id/finpoint/lib/app"
	tokencmd "code.asaba.co.id/mc/token/v2/cmd"
)

func init() {
	app.SetCodeAndDesc("token", "Token Service")
}

func main() {
	tokencmd.Run()
}
