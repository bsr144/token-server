package tokenclient

import (
	. "code.asaba.co.id/finpoint/lib/builtin"
	restclient "code.asaba.co.id/finpoint/lib/rest/client"
	restmodel "code.asaba.co.id/finpoint/lib/rest/model"

	"code.asaba.co.id/finpoint/lib/app"
	"code.asaba.co.id/mc/token/v2/model"
)

type TokenClient struct {
	rc *restclient.RestClient
}

func NewTokenClient() *TokenClient {
	var rc *restclient.RestClient
	if app.AppCode != "token" {
		Debug("Set App Code For Token client to 'token'")
		rc = restclient.NewRestClient("token", "Token Client", "")
	} else {
		rc = restclient.NewRestClient()
	}
	tc := TokenClient{rc: rc}
	tc.RegisterCardSubCommand()
	return &tc
}

func init() {
	Init()
}

func Init() {
	def = NewTokenClient()
}

var (
	def *TokenClient
)

func CreateCardToken(partyCode string, contextCode string, cardURI string, userID string) (error, restmodel.RestResponse) {
	return def.CreateCardToken(partyCode, contextCode, cardURI, userID)
}

func (tc *TokenClient) CreateCardToken(partyCode string, contextCode string, cardURI string, userID string) (error, restmodel.RestResponse) {
	var err error
	body := model.CardTokenRequest{}
	body.PartyCode = partyCode
	body.ContextCode = contextCode
	body.CardURI = cardURI
	body.UserID = userID
	resp := restmodel.RestResponse{}
	err = def.rc.GetHttpRestClient().Request(CREATE_TOKEN_ENDPOINT_RU, nil, body, &resp)

	if !IsError(err) {
		Info("- %s", resp.StatusDesc)
	}

	return err, resp

}

func QueryCardToken(partyCode string, contextCode string, cardURI string, userID string) (error, restmodel.RestResponse) {
	return def.QueryCardToken(partyCode, contextCode, cardURI, userID)
}

func (tc *TokenClient) QueryCardToken(partyCode string, contextCode string, CardToken string, UserID string) (error, restmodel.RestResponse) {
	var err error
	body := model.CardTokenResponse{}
	body.PartyCode = partyCode
	body.ContextCode = contextCode
	body.CardToken = CardToken
	body.UserID = UserID
	resp := restmodel.RestResponse{}
	err = def.rc.GetHttpRestClient().Request(GET_TOKEN_ENDPOINT_RU, nil, body, &resp)

	if !IsError(err) {
		Info("- %s", resp.StatusDesc)
	}

	return err, resp

}

func DeleteCardToken(partyCode string, contextCode string, cardURI string, userID string) (error, restmodel.RestResponse) {
	return def.DeleteCardToken(partyCode, contextCode, cardURI, userID)
}

func (tc *TokenClient) DeleteCardToken(partyCode string, contextCode string, CardToken string, UserID string) (error, restmodel.RestResponse) {
	var err error
	body := model.CardTokenResponse{}
	body.PartyCode = partyCode
	body.ContextCode = contextCode
	body.CardToken = CardToken
	body.UserID = UserID
	resp := restmodel.RestResponse{}
	err = tc.rc.GetHttpRestClient().Request(DEL_TOKEN_ENDPOINT_RU, nil, body, &resp)

	if !IsError(err) {
		Info("- %s", resp.StatusDesc)
	}

	return err, resp

}
