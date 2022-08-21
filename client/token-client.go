package tokenclient

import (
	. "code.asaba.co.id/finpoint/lib/builtin"
	restclient "code.asaba.co.id/finpoint/lib/rest/client"
	"code.asaba.co.id/finpoint/lib/version"

	"code.asaba.co.id/finpoint/lib/rest"
	tokenconstant "code.asaba.co.id/mc/token/constant"
	"code.asaba.co.id/mc/token/model"
	webmodel "code.asaba.co.id/mc/token/model/web"
)

func init() {
	version.SetAppCodeAndDesc("token", "Token Service")
	def = restclient.NewRestClient()
}

var (
	def *restclient.RestClient

	CREATE_TOKEN_ENDPOINT rest.RestURL = rest.RestURL{
		Endpoint: tokenconstant.CREATE_TOKEN_ENDPOINT,
		Method:   rest.PostRequestMethod,
	}

	GET_TOKEN_ENDPOINT rest.RestURL = rest.RestURL{
		Endpoint: tokenconstant.GET_TOKEN_ENDPOINT,
		Method:   rest.PostRequestMethod,
	}

	DEL_TOKEN_ENDPOINT rest.RestURL = rest.RestURL{
		Endpoint: tokenconstant.DEL_TOKEN_ENDPOINT,
		Method:   rest.PostRequestMethod,
	}
)

func CreateCardToken(partyCode string, contextCode string, cardURI string, userID string) (error, webmodel.WebResponse) {
	var err error
	body := model.CardTokenRequest{}
	body.PartyCode = partyCode
	body.ContextCode = contextCode
	body.CardURI = cardURI
	body.UserID = userID
	resp := webmodel.WebResponse{}
	err = def.GetHttpRestClient().Request(CREATE_TOKEN_ENDPOINT, nil, body, &resp)

	if !IsError(err) {
		Info("- %s", resp.StatusDesc)
	}

	return err, resp

}

func QueryCardToken(partyCode string, contextCode string, CardToken string, UserID string) (error, webmodel.WebResponse) {
	var err error
	body := model.CardTokenResponse{}
	body.PartyCode = partyCode
	body.ContextCode = contextCode
	body.CardToken = CardToken
	body.UserID = UserID
	resp := webmodel.WebResponse{}
	err = def.GetHttpRestClient().Request(GET_TOKEN_ENDPOINT, nil, body, &resp)

	if !IsError(err) {
		Info("- %s", resp.StatusDesc)
	}

	return err, resp

}

func DeleteCardToken(partyCode string, contextCode string, CardToken string, UserID string) (error, webmodel.WebResponse) {
	var err error
	body := model.CardTokenResponse{}
	body.PartyCode = partyCode
	body.ContextCode = contextCode
	body.CardToken = CardToken
	body.UserID = UserID
	resp := webmodel.WebResponse{}
	err = def.GetHttpRestClient().Request(DEL_TOKEN_ENDPOINT, nil, body, &resp)

	if !IsError(err) {
		Info("- %s", resp.StatusDesc)
	}

	return err, resp

}
