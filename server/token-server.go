package tokenserver

import (
	"net/http"

	restserver "code.asaba.co.id/finpoint/lib/rest/server"
	"code.asaba.co.id/finpoint/lib/version"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"

	"code.asaba.co.id/finpoint/lib/args"
	"code.asaba.co.id/finpoint/lib/rest"
	tokenconstant "code.asaba.co.id/mc/token/constant"
	tokendb "code.asaba.co.id/mc/token/db"
)

var (
	rs            *restserver.RestServer
	serverCommand *args.CmdLine
)

type TokenServer struct {
	rs  *restserver.RestServer
	tdb *tokendb.TokenDB
	db  *gorm.DB
}

var (
	def *TokenServer
)

func Init() {
	def = NewTokenServer()
}

func NewTokenServer() *TokenServer {
	rs = restserver.NewRestServer(version.AppCode, version.AppDesc)
	ts := TokenServer{rs: rs, tdb: tokendb.NewTokenDB()}
	ts.RegisterHandler()
	ts.RegisterCardSubCommand()
	return &ts
}

func (ts *TokenServer) CheckDBStatus(next echo.HandlerFunc) echo.HandlerFunc {
	if ts.db == nil {
		db, err := ts.tdb.GetDB()
		if err != nil {
			return func(c echo.Context) error {
				status := rest.GetRestResponse(rest.RestStatusErrorCode(tokenconstant.DB_CONNECTION_IS_NOT_VALID))
				return c.JSON(http.StatusOK, status)
			}
		} else {
			ts.db = db
			return func(c echo.Context) error {
				next(c)
				return nil
			}
		}
	}

	return func(c echo.Context) error {
		next(c)

		return nil
	}
}

func (ts *TokenServer) RegisterHandler() {
	ts.rs.GET(tokenconstant.ROOT_ENDPOINT, ts.Main)
	ts.rs.POST(tokenconstant.CREATE_TOKEN_ENDPOINT, ts.CreateCardToken, ts.CheckDBStatus)
	ts.rs.POST(tokenconstant.GET_TOKEN_ENDPOINT, ts.QueryCardToken, ts.CheckDBStatus)
	ts.rs.POST(tokenconstant.DEL_TOKEN_ENDPOINT, ts.DeleteCardToken, ts.CheckDBStatus)
}
