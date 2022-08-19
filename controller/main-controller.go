package controller

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"time"

	"code.asaba.co.id/finpoint/lib/args"
	. "code.asaba.co.id/finpoint/lib/builtin"
	configmanager "code.asaba.co.id/finpoint/lib/config/manager"

	"code.asaba.co.id/finpoint/lib/common"
	"code.asaba.co.id/finpoint/lib/crypto"
	"code.asaba.co.id/finpoint/lib/vault"
	"code.asaba.co.id/mc/token/constant"
	tokenModel "code.asaba.co.id/mc/token/model"
	webmodel "code.asaba.co.id/mc/token/model/web"
	"code.asaba.co.id/mc/token/tokenconfig"
	dbutil "code.asaba.co.id/mc/token/util/db"
	webutil "code.asaba.co.id/mc/token/util/web"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

const (
	CARD_TRANSIT_ENDPOINT   string = "cards"
	CONFIG_TRANSIT_ENDPOINT string = "configs"
)

var ()

type MainContoller struct {
	e  *echo.Echo
	db *gorm.DB
}

func init() {
}

func NewMainController() *MainContoller {
	t := MainContoller{}
	t.e = echo.New()
	t.e.HideBanner = true
	t.e.Use(t.CheckVaultStatus)
	t.RefreshVaultToken()
	return &t
}

func (m *MainContoller) RefreshVaultToken() {
	go func() {
		for true {
			strTime := common.DateToString(time.Now(), "DD-MM-YYYY hh24:mm:ss")
			Info("Refresh vault token at %s", strTime)
			time.Sleep(24 * time.Hour)
			vault.RefreshTokens()
		}
	}()
}

func (m *MainContoller) CheckVaultStatus(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		path := c.Path()

		status := webutil.GetWebResponse(webutil.TOKEN_SERVICE_NOT_READY)
		if path == "/status" || path == "/unseal" || vault.IsCurrentSealPasswordValid() {
			next(c)
		} else {
			status = m.QueryTokenServiceStatus()
			return c.JSON(http.StatusOK, status)
		}
		return nil
	}
}

func (m *MainContoller) Start() {
	var err error
	m.e.Use(m.CheckVaultStatus)
	serverListen := configmanager.GetConfigItemValue(tokenconfig.TOKEN_SERVER_LISTEN_CI).(string)

	isSecure := args.GetCmdFlagValue(tokenconfig.TOKEN_SECURE_CKEY) == "yes"
	if isSecure {
		var clCert []byte

		caCertFile := configmanager.GetConfigItemValue(tokenconfig.CA_CERT_FILE_CI).(string)
		Debug("Using CA Certificate file: %s", caCertFile)

		serverCertFile := configmanager.GetConfigItemValue(tokenconfig.SERVER_CERT_FILE_CI).(string)
		serverKeyFile := configmanager.GetConfigItemValue(tokenconfig.SERVER_KEY_FILE_CI).(string)
		Debug("Token service is using certificate files and Key: %s, %s", serverCertFile, serverKeyFile)

		clCert, err = ioutil.ReadFile(caCertFile)
		if !IsError(err) {
			clCertPool := x509.NewCertPool()
			clCertPool.AppendCertsFromPEM(clCert)
			s := http.Server{
				Addr:    serverListen,
				Handler: m.e, // set Echo as handler
				TLSConfig: &tls.Config{
					ClientCAs: clCertPool,
					//ClientAuth: tls.RequestClientCert,
					ClientAuth: tls.RequireAndVerifyClientCert,
					//MinVersion: 1, // customize TLS configuration
				},
			}
			if !IsError(err) {
				m.AnnounceServerStarted(serverListen, isSecure)
				if err = s.ListenAndServeTLS(serverCertFile, serverKeyFile); err != http.ErrServerClosed {
					if IsError(err) {
						Error("Failed to start secure server. Server stopped.\nDetail: %s", err.Error())
					}
				}
			}
		} else {
			Error("Failed to read CA certificate file. Server stopped.")
		}
	} else {
		m.AnnounceServerStarted(serverListen, isSecure)
		m.e.Logger.Fatal(m.e.Start(serverListen))
	}
}

func (m *MainContoller) AnnounceServerStarted(serverListen string, isSecure bool) {
	secured := ""
	if isSecure {
		secured = "secured"
	}
	Info("Token %s service is started (%s).", secured, serverListen)
}

func (m *MainContoller) RegisterHandler() {
	m.e.GET(constant.ROOT_ENDPOINT, m.Main)
	m.e.GET(constant.STATUS_ENDPOINT, m.GetTokenServiceStatus)
	m.e.POST(constant.UNSEAL_ENDPOINT, m.UnsealTokenService)
	m.e.POST(constant.VAULT_UNSEAL_ENDPOINT, m.UnsealVaultService)
	m.e.POST(constant.VAULT_TOKEN_ENDPOINT, m.SetVaultToken)
	m.e.POST(constant.CREATE_TOKEN_ENDPOINT, m.CreateCardToken)
	m.e.POST(constant.GET_TOKEN_ENDPOINT, m.QueryCardToken)
	m.e.POST(constant.DEL_TOKEN_ENDPOINT, m.DeleteCardToken)
	m.e.POST(constant.ENCRYPT_CONFIG_ENDPOINT, m.EncryptConfig)

}

func (m *MainContoller) EncryptConfig(c echo.Context) error {
	var u tokenModel.EncryptConfigResponseRequest

	c.Bind(&u)

	vr := vault.EncryptString(CONFIG_TRANSIT_ENDPOINT, u.PlainText)
	u.Ciphertext = vr.Data.Ciphertext

	return c.JSON(http.StatusOK, u)

}

func (m *MainContoller) Main(c echo.Context) error {
	return c.String(http.StatusOK, "Token App Service is running")
}

func (m *MainContoller) SetVaultToken(c echo.Context) error {
	var u tokenModel.TokenUnsealRequest

	c.Bind(&u)
	if u.UserToken != "" {
		vault.SetUserToken(u.UserToken)
	}
	if u.AdminToken != "" {
		vault.SetAdminToken(u.AdminToken)
	}
	status := m.QueryTokenServiceStatus()

	return c.JSON(http.StatusOK, status)
}

func (m *MainContoller) UnsealVaultService(c echo.Context) error {
	var u tokenModel.TokenUnsealRequest
	c.Bind(&u)
	if u.VaultUnsealKey != "" {
		vault.UnsealVault(u.VaultUnsealKey)
	}
	status := m.QueryTokenServiceStatus()

	return c.JSON(http.StatusOK, status)
}

func (m *MainContoller) QueryTokenServiceStatus() webmodel.WebResponse {
	status := webutil.GetWebResponse(webutil.NORMAL_TOKEN_SERVICE)
	vaultStatuses := vault.QueryVaultStatus(CONFIG_TRANSIT_ENDPOINT, CARD_TRANSIT_ENDPOINT)
	if vaultStatuses[0].StatusCode != vault.NORMAL_SERVICE {
		status = webutil.GetWebResponse(webutil.TOKEN_SERVICE_NOT_READY)
		for _, vaultStatus := range vaultStatuses {
			status.StatusDesc += "\n- " + vaultStatus.StatusDesc
			switch vaultStatus.StatusCode {
			case vault.SERVICE_IS_SEALED:
				status.StatusDesc += " Please unseal by using 'service unseal' command or via '/unseal' url"
			case vault.ENCRYPTION_SERVICE_IS_SEALED:
				status.StatusDesc += "\n  Please unseal by using 'vault unseal' command or via '/vault/unseal' url"
			}
		}
	} else {
		if vaultStatuses[0].StatusCode == vault.NORMAL_SERVICE {
			dbutil.InitDB()
			var err error
			m.db, err = dbutil.GetDB()
			if err != nil {
				status = webutil.GetWebResponse(webutil.DB_CONNECTION_IS_NOT_VALID)
				status.StatusDesc = status.StatusDesc + ", detail: " + err.Error()
			}
		}
	}
	return status
}

func (m *MainContoller) GetTokenServiceStatus(c echo.Context) error {
	status := m.QueryTokenServiceStatus()
	return c.JSON(http.StatusOK, status)
}

func (m *MainContoller) UnsealTokenService(c echo.Context) error {
	status := webutil.GetWebResponse(webutil.NORMAL_TOKEN_SERVICE)
	var u tokenModel.TokenUnsealRequest

	c.Bind(&u)
	if u.UnsealKey == "" {
		status = webutil.GetWebResponse(webutil.SEALED_PASSWORD_IS_EMPTY)
	} else {
		sealPassword := u.UnsealKey
		if !vault.IsSealPasswordValid(sealPassword, false) {
			status = webutil.GetWebResponse(webutil.SEALED_PASSWORD_IS_NOT_VALID)
		} else {
			vault.SetSealPassword(sealPassword, false)
			status = m.QueryTokenServiceStatus()
		}
	}

	return c.JSON(http.StatusOK, status)
}

func (m *MainContoller) CreateCardToken(c echo.Context) error {
	status := webutil.GetWebResponse(webutil.NORMAL_TOKEN_SERVICE)

	ctr := tokenModel.CardTokenRequest{}
	c.Bind(&ctr)
	oriContextCode := ctr.ContextCode
	if ctr.ContextCode == "" {
		ctr.ContextCode = "default"
	}

	ect := crypto.GetSHA256String(ctr.ContextCode)
	ctvc := crypto.GetSHA256String(ctr.CardURI)
	ct := tokenModel.CardToken{
		PartyCode:               ctr.PartyCode,
		ContextCode:             ect,
		CardTokenValidationCode: ctvc,
	}

	result := m.db.Select("card_token_code").Take(&ct)
	if result.RowsAffected > 0 {
		status = webutil.GetWebResponse(webutil.DUPLICATE_CARD_INFO)
	} else {
		uuid := common.GetShortUUID()
		ct.CardTokenCode = uuid[0:4] + "-" + uuid[4:8] + "-" + uuid[8:12] + "-" + uuid[12:16]
		ct.CardTokenValue = vault.EncryptString(CARD_TRANSIT_ENDPOINT, ctr.CardURI).Data.Ciphertext
		ct.CreatedBy = ctr.UserID
		result := m.db.Create(&ct)
		if result.RowsAffected > 0 {
			status.StatusDesc = "Card token created."
		} else {
			status = webutil.GetWebResponse(webutil.TOKEN_CREATION_ERROR)
			status.StatusDesc += " Detail: " + result.Error.Error()
		}
	}
	//Info("############### Card Token: ", ct.CardTokenCode)
	if ct.CardTokenCode != "" {
		resp := tokenModel.CardTokenResponse{
			PartyCode:   ctr.PartyCode,
			ContextCode: oriContextCode,
			CardToken:   ct.CardTokenCode,
		}
		status.Data = resp
	}

	go m.InsertActivitylog("create token", ctr.UserID, ct.CardTokenCode, status)

	return c.JSON(http.StatusOK, status)

}

func (m *MainContoller) InsertActivitylog(action string, UserID string, param string, status webmodel.WebResponse) error {
	act := tokenModel.Activity{}
	act.Action = action
	act.UserID = UserID
	act.ActivityTime = time.Now()
	act.Parameter = param
	actStatus := "success"
	if webutil.WebStatusErrorCode(status.StatusCode) != webutil.NORMAL_TOKEN_SERVICE {
		actStatus = status.StatusDesc
	}
	act.Status = actStatus
	result := m.db.Create(&act)
	return result.Error
}

func (m *MainContoller) QueryCardToken(c echo.Context) error {
	status := webutil.GetWebResponse(webutil.NORMAL_TOKEN_SERVICE)

	ctr := tokenModel.CardTokenResponse{}
	c.Bind(&ctr)
	bytes, _ := json.Marshal(ctr)
	Debug("Getting input for query: %v", string(bytes))

	oriContextCode := ctr.ContextCode
	if ctr.ContextCode == "" {
		ctr.ContextCode = "default"
	}
	ect := crypto.GetSHA256String(ctr.ContextCode)

	ct := tokenModel.CardToken{
		PartyCode:     ctr.PartyCode,
		ContextCode:   ect,
		CardTokenCode: ctr.CardToken,
	}

	result := m.db.Select("party_code", "context_code", "card_token_value").
		Where("\"card_token\".\"card_token_code\" = ?", ctr.CardToken).Find(&ct)

	if result.RowsAffected > 0 {
		cr := tokenModel.CardTokenRequest{
			PartyCode:   ct.PartyCode,
			ContextCode: oriContextCode,
			CardURI:     vault.DecryptString(CARD_TRANSIT_ENDPOINT, ct.CardTokenValue).Data.Plaintext,
		}
		status.StatusDesc = "Card token is valid."
		status.Data = cr

	} else {
		status = webutil.GetWebResponse(webutil.TOKEN_NOT_FOUND_ERROR)
	}

	go m.InsertActivitylog("query token", ctr.UserID, ctr.CardToken, status)
	return c.JSON(http.StatusOK, status)

}

func (m *MainContoller) DeleteCardToken(c echo.Context) error {
	status := webutil.GetWebResponse(webutil.NORMAL_TOKEN_SERVICE)

	ctr := tokenModel.CardTokenResponse{}
	c.Bind(&ctr)

	if ctr.ContextCode == "" {
		ctr.ContextCode = "default"
	}
	oriContextCode := ctr.ContextCode
	ect := crypto.GetSHA256String(oriContextCode)

	ct := tokenModel.CardToken{
		PartyCode:     ctr.PartyCode,
		ContextCode:   ect,
		CardTokenCode: ctr.CardToken,
	}

	result := m.db.Where("\"card_token\".\"card_token_code\" = ?", ctr.CardToken).Find(&ct)

	if result.RowsAffected > 0 {
		hist := tokenModel.CardTokenHist{}

		hist.PartyCode = ct.PartyCode
		hist.CardTokenCode = ct.CardTokenCode
		hist.CardTokenValidationCode = ct.CardTokenValidationCode
		hist.CardTokenValue = ct.CardTokenValue
		hist.ContextCode = ct.ContextCode
		hist.CreatedAt = ct.CreatedAt
		hist.CreatedBy = ct.CreatedBy
		hist.DeletedAt = time.Now()
		hist.DeletedBy = ctr.UserID

		m.db.Create(&hist)
		m.db.Delete(&ct)

		status.StatusDesc = "Card token is deleted."
		status.Data = ctr

	} else {
		status = webutil.GetWebResponse(webutil.TOKEN_NOT_FOUND_ERROR)
	}
	go m.InsertActivitylog("delete token", ctr.UserID, ctr.CardToken, status)

	return c.JSON(http.StatusOK, status)

}
