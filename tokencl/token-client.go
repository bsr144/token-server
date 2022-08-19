package tokencl

import (
	"os"

	. "code.asaba.co.id/finpoint/lib/builtin"

	"code.asaba.co.id/finpoint/lib/args"
	"code.asaba.co.id/finpoint/lib/rest"
	secureclient "code.asaba.co.id/finpoint/lib/secure/client"
	"code.asaba.co.id/finpoint/lib/vault"
	"code.asaba.co.id/mc/token/constant"
	"code.asaba.co.id/mc/token/model"
	webmodel "code.asaba.co.id/mc/token/model/web"
	"code.asaba.co.id/mc/token/tokenconfig"
)

type TokenClient struct {
	baseUrl string
}

var (
	def *TokenClient

	STATUS_ENDPOINT rest.RestURL = rest.RestURL{
		Endpoint: constant.STATUS_ENDPOINT,
		Method:   rest.GetRequestMethod,
	}

	UNSEAL_ENDPOINT rest.RestURL = rest.RestURL{
		Endpoint: constant.UNSEAL_ENDPOINT,
		Method:   rest.PostRequestMethod,
	}

	VAULT_UNSEAL_ENDPOINT rest.RestURL = rest.RestURL{
		Endpoint: constant.VAULT_UNSEAL_ENDPOINT,
		Method:   rest.PostRequestMethod,
	}
	VAULT_TOKEN_ENDPOINT rest.RestURL = rest.RestURL{
		Endpoint: constant.VAULT_TOKEN_ENDPOINT,
		Method:   rest.PostRequestMethod,
	}

	CREATE_TOKEN_ENDPOINT rest.RestURL = rest.RestURL{
		Endpoint: constant.CREATE_TOKEN_ENDPOINT,
		Method:   rest.PostRequestMethod,
	}

	GET_TOKEN_ENDPOINT rest.RestURL = rest.RestURL{
		Endpoint: constant.GET_TOKEN_ENDPOINT,
		Method:   rest.PostRequestMethod,
	}

	DEL_TOKEN_ENDPOINT rest.RestURL = rest.RestURL{
		Endpoint: constant.DEL_TOKEN_ENDPOINT,
		Method:   rest.PostRequestMethod,
	}

	ENCRYPT_CONFIG_ENDPOINT rest.RestURL = rest.RestURL{
		Endpoint: constant.ENCRYPT_CONFIG_ENDPOINT,
		Method:   rest.PostRequestMethod,
	}
)

func NewTokenClient() *TokenClient {
	t := TokenClient{}
	return &t
}

func Init() {
	if def == nil {
		def = NewTokenClient()
		def.Init()
	}
}

func (t *TokenClient) Init() {
	t.baseUrl = args.GetCmdFlagValue(tokenconfig.TOKEN_SERVER_ADDRESS_CKEY)

	if t.baseUrl == "" {
		Info("Please set TOKEN_SERVER_ADDRESS environment variable to communicate with token service.")
		os.Exit(0)
	}

	Debug("The service address is: %s", t.baseUrl)
	rest.SetBaseUrl(t.baseUrl)

	caCertFile := args.GetCmdFlagValue(tokenconfig.CA_CERT_FILE_CKEY)
	clientCertFile := args.GetCmdFlagValue(tokenconfig.CLIENT_CERT_FILE_CKEY)
	clientKeyFile := args.GetCmdFlagValue(tokenconfig.CLIENT_KEY_FILE_CKEY)

	Debug("Token client is configured using cert files: %s, %s, %s", caCertFile, clientCertFile, clientKeyFile)

	if caCertFile != "" {
		IsError(rest.SetCACertificate(caCertFile), true)
	}
	if clientCertFile != "" {
		IsError(rest.SetClientCertificate(clientCertFile, clientKeyFile), true)
	}
}

func GetTokenServiceStatus() error {
	return def.GetTokenServiceStatus()
}

func (t *TokenClient) GetTokenServiceStatus() error {
	var err error
	// rest.SkipVerifyInsecureCertificate(true)
	resp := webmodel.WebResponse{}
	err = rest.Request(STATUS_ENDPOINT, nil, nil, &resp)
	if !IsError(err) {
		Info("%s", resp.StatusDesc)
	}
	return err
}

func UnsealTokenService(sealPassword string) error {
	return def.UnsealTokenService(sealPassword)
}

func (t *TokenClient) UnsealTokenService(sealPassword string) error {
	var err error
	body := model.TokenUnsealRequest{}
	body.UnsealKey = sealPassword
	resp := webmodel.WebResponse{}
	err = rest.Request(UNSEAL_ENDPOINT, nil, body, &resp)

	if !IsError(err) {
		Info("- %s", resp.StatusDesc)
	}

	return err

}

func EncryptConfig(value string) (model.EncryptConfigResponseRequest, error) {
	return def.EncryptConfig(value)
}

func (t *TokenClient) EncryptConfig(value string) (model.EncryptConfigResponseRequest, error) {
	var err error
	body := model.EncryptConfigResponseRequest{}
	body.PlainText = value
	resp := model.EncryptConfigResponseRequest{}
	Info("############## endpoint: %s%s", t.baseUrl, ENCRYPT_CONFIG_ENDPOINT.Endpoint)
	err = rest.Request(ENCRYPT_CONFIG_ENDPOINT, nil, body, &resp)
	return resp, err

}

func UnsealVaultService(sealPassword string) error {
	return def.UnsealVaultService(sealPassword)
}

func (t *TokenClient) UnsealVaultService(sealPassword string) error {
	var err error
	body := model.TokenUnsealRequest{}
	body.VaultUnsealKey = sealPassword
	resp := webmodel.WebResponse{}
	err = rest.Request(VAULT_UNSEAL_ENDPOINT, nil, body, &resp)

	if !IsError(err) {
		Info("- %s", resp.StatusDesc)
	}

	return err

}

func SetVaultToken(userToken string, adminToken string) error {
	return def.SetVaultToken(userToken, adminToken)
}

func (t *TokenClient) SetVaultToken(userToken string, adminToken string) error {
	var err error
	body := model.TokenUnsealRequest{}
	body.UserToken = userToken
	body.AdminToken = adminToken
	resp := webmodel.WebResponse{}
	err = rest.Request(VAULT_TOKEN_ENDPOINT, nil, body, &resp)

	if !IsError(err) {
		Info("- %s", resp.StatusDesc)
	}

	return err

}

func SetVaultTokenFromSecureService() {
	def.SetVaultTokenFromSecureService()
}

func (t *TokenClient) SetVaultTokenFromSecureService() {
	sc := secureclient.NewSecureClient()
	sealPassword := sc.GetSealKey()
	if sealPassword == "" {
		Info("Cannot get default seal key from secure service")
	} else {
		if vault.IsSealPasswordValid(sealPassword, true) {
			vault.SetSealPassword(sealPassword, false)
		} else {
			Info("Seal password provided by secure service is not valid")
		}
	}

}

func CreateCardToken(partyCode string, contextCode string, cardURI string, userID string) (error, webmodel.WebResponse) {
	return def.CreateCardToken(partyCode, contextCode, cardURI, userID)
}

func (t *TokenClient) CreateCardToken(partyCode string, contextCode string, cardURI string, userID string) (error, webmodel.WebResponse) {
	var err error
	body := model.CardTokenRequest{}
	body.PartyCode = partyCode
	body.ContextCode = contextCode
	body.CardURI = cardURI
	body.UserID = userID
	resp := webmodel.WebResponse{}
	err = rest.Request(CREATE_TOKEN_ENDPOINT, nil, body, &resp)

	if !IsError(err) {
		Info("- %s", resp.StatusDesc)
	}

	return err, resp

}

func QueryCardToken(partyCode string, contextCode string, CardToken string, UserID string) (error, webmodel.WebResponse) {
	return def.QueryCardToken(partyCode, contextCode, CardToken, UserID)
}

func (t *TokenClient) QueryCardToken(partyCode string, contextCode string, CardToken string, UserID string) (error, webmodel.WebResponse) {
	var err error
	body := model.CardTokenResponse{}
	body.PartyCode = partyCode
	body.ContextCode = contextCode
	body.CardToken = CardToken
	body.UserID = UserID
	resp := webmodel.WebResponse{}
	err = rest.Request(GET_TOKEN_ENDPOINT, nil, body, &resp)

	if !IsError(err) {
		Info("- %s", resp.StatusDesc)
	}

	return err, resp

}
func DeleteCardToken(partyCode string, contextCode string, CardToken string, UserID string) (error, webmodel.WebResponse) {
	return def.DeleteCardToken(partyCode, contextCode, CardToken, UserID)
}

func (t *TokenClient) DeleteCardToken(partyCode string, contextCode string, CardToken string, UserID string) (error, webmodel.WebResponse) {
	var err error
	body := model.CardTokenResponse{}
	body.PartyCode = partyCode
	body.ContextCode = contextCode
	body.CardToken = CardToken
	body.UserID = UserID
	resp := webmodel.WebResponse{}
	err = rest.Request(DEL_TOKEN_ENDPOINT, nil, body, &resp)

	if !IsError(err) {
		Info("- %s", resp.StatusDesc)
	}

	return err, resp

}
