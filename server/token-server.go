package tokenserver

import (
	restserver "code.asaba.co.id/finpoint/lib/rest/server"

	"code.asaba.co.id/finpoint/lib/app"
	"code.asaba.co.id/finpoint/lib/args"
	tokenconstant "code.asaba.co.id/mc/token/v2/constant"
	tokendb "code.asaba.co.id/mc/token/v2/db"
)

var (
	serverCommand *args.CmdLine
)

type TokenServer struct {
	tdb *tokendb.TokenDB
	rs  *restserver.RestServer
}

var (
	def *TokenServer
)

func Init() {
	def = NewTokenServer()
}

func NewTokenServer() *TokenServer {
	ts := TokenServer{
		tdb: tokendb.NewTokenDB(),
		rs:  restserver.NewRestServer(app.AppCode, app.AppDesc),
	}
	ts.RegisterHandler()
	return &ts
}

func (ts *TokenServer) RegisterHandler() {
	ts.rs.GET(tokenconstant.ROOT_ENDPOINT, ts.Main)
	ts.rs.POST(tokenconstant.CREATE_TOKEN_ENDPOINT, ts.CreateCardToken)
	ts.rs.POST(tokenconstant.GET_TOKEN_ENDPOINT, ts.QueryCardToken)
	ts.rs.POST(tokenconstant.DEL_TOKEN_ENDPOINT, ts.DeleteCardToken)
}
