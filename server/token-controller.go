package tokenserver

import (
	"encoding/json"
	"net/http"
	"time"

	. "code.asaba.co.id/finpoint/lib/builtin"
	restmodel "code.asaba.co.id/finpoint/lib/rest/model"

	"code.asaba.co.id/finpoint/lib/app"
	"code.asaba.co.id/finpoint/lib/common"
	"code.asaba.co.id/finpoint/lib/crypto"
	"code.asaba.co.id/finpoint/lib/rest"
	"code.asaba.co.id/finpoint/lib/vault"
	tokenconstant "code.asaba.co.id/mc/token/v2/constant"
	tokenModel "code.asaba.co.id/mc/token/v2/model"
	"github.com/labstack/echo/v4"
)

const (
	CARD_TRANSIT_ENDPOINT   string = "cards"
	CONFIG_TRANSIT_ENDPOINT string = "configs"
)

var ()

type TokenContoller struct {
}

func init() {
}

func (ts *TokenServer) Main(c echo.Context) error {
	return c.String(http.StatusOK, app.AppDesc+" is running")
}

func (ts *TokenServer) CreateCardToken(c echo.Context) error {
	status := rest.GetRestResponse(rest.NORMAL_REST_SERVICE)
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

	isTransactionSuccess := false
	db := ts.rs.DB.Begin()
	result := db.Select("card_token_code").Take(&ct)
	if result.RowsAffected > 0 {
		status = rest.GetRestResponse(rest.RestStatusErrorCode(tokenconstant.DUPLICATE_CARD_INFO))
	} else {
		uuid := common.GetShortUUID()
		ct.CardTokenCode = uuid[0:4] + "-" + uuid[4:8] + "-" + uuid[8:12] + "-" + uuid[12:16]
		ct.CardTokenValue = vault.EncryptString(CARD_TRANSIT_ENDPOINT, ctr.CardURI).Data.Ciphertext
		ct.CreatedBy = ctr.UserID
		result := db.Create(&ct)
		if result.RowsAffected > 0 {
			isTransactionSuccess = true
			status.StatusDesc = "Card token created."
		} else {
			status = rest.GetRestResponse(rest.RestStatusErrorCode(tokenconstant.TOKEN_CREATION_ERROR))
			status.StatusDesc += " Detail: " + result.Error.Error()
		}
	}
	if ct.CardTokenCode != "" {
		resp := tokenModel.CardTokenResponse{
			PartyCode:   ctr.PartyCode,
			ContextCode: oriContextCode,
			CardToken:   ct.CardTokenCode,
		}
		status.Data = resp
	}

	if isTransactionSuccess {
		db.Commit()
	} else {
		db.Rollback()
	}

	go ts.InsertActivitylog("create token", ctr.UserID, ct.CardTokenCode, status)

	return c.JSON(http.StatusOK, status)

}

func (ts *TokenServer) InsertActivitylog(action string, UserID string, param string, status restmodel.RestResponse) error {
	act := tokenModel.Activity{}
	act.Action = action
	act.UserID = UserID
	act.ActivityTime = time.Now()
	act.Parameter = param
	actStatus := "success"
	if rest.RestStatusErrorCode(status.StatusCode) != rest.NORMAL_REST_SERVICE {
		actStatus = status.StatusDesc
	}
	act.Status = actStatus
	db := ts.rs.DB.Begin()
	result := db.Create(&act)
	if result.RowsAffected > 0 {
		db.Commit()
	} else {
		db.Rollback()
	}
	return result.Error
}

func (ts *TokenServer) QueryCardToken(c echo.Context) error {
	status := rest.GetRestResponse(rest.NORMAL_REST_SERVICE)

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

	result := ts.rs.DB.Select("party_code", "context_code", "card_token_value").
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
		status = rest.GetRestResponse(rest.RestStatusErrorCode(tokenconstant.TOKEN_NOT_FOUND_ERROR))
	}

	go ts.InsertActivitylog("query token", ctr.UserID, ctr.CardToken, status)
	return c.JSON(http.StatusOK, status)

}

func (ts *TokenServer) DeleteCardToken(c echo.Context) error {
	status := rest.GetRestResponse(rest.NORMAL_REST_SERVICE)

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
	isTransactionSuccess := false
	db := ts.rs.DB.Begin()

	result := db.Where("\"card_token\".\"card_token_code\" = ?", ctr.CardToken).Find(&ct)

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

		db.Create(&hist)
		db.Delete(&ct)

		status.StatusDesc = "Card token is deleted."
		status.Data = ctr
		isTransactionSuccess = true

	} else {
		status = rest.GetRestResponse(rest.RestStatusErrorCode(tokenconstant.TOKEN_NOT_FOUND_ERROR))
	}

	if isTransactionSuccess {
		db.Commit()
	} else {
		db.Rollback()
	}

	go ts.InsertActivitylog("delete token", ctr.UserID, ctr.CardToken, status)

	return c.JSON(http.StatusOK, status)

}
