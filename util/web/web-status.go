package webutil

import (
	webmodel "codes.asaba.co.id/mc/token/model/web"
)

type WebStatusErrorCode string

const (
	NORMAL_TOKEN_SERVICE         WebStatusErrorCode = "TOK-00000"
	TOKEN_SERVICE_NOT_READY      WebStatusErrorCode = "TOK-00010"
	SEALED_PASSWORD_IS_EMPTY     WebStatusErrorCode = "TOK-00020"
	SEALED_PASSWORD_IS_NOT_VALID WebStatusErrorCode = "TOK-00022"
	DB_CONNECTION_IS_NOT_VALID   WebStatusErrorCode = "TOK-00040"
	DUPLICATE_CARD_INFO          WebStatusErrorCode = "TOK-00050"
	TOKEN_NOT_FOUND_ERROR        WebStatusErrorCode = "TOK-00052"
	TOKEN_CREATION_ERROR         WebStatusErrorCode = "TOK-00054"
)

type WebStatus struct {
	we map[WebStatusErrorCode]string
}

var (
	def WebStatus
)

func init() {
	def = NewWebStatus()
}

func NewWebStatus() WebStatus {
	we := make(map[WebStatusErrorCode]string)

	we[NORMAL_TOKEN_SERVICE] = "Token service status is normal"
	we[TOKEN_SERVICE_NOT_READY] = "Token Service is not ready"
	we[SEALED_PASSWORD_IS_EMPTY] = "The provided seal password is empty"
	we[SEALED_PASSWORD_IS_NOT_VALID] = "The provided seal password is not valid"
	we[DB_CONNECTION_IS_NOT_VALID] = "The database is not available"

	we[DUPLICATE_CARD_INFO] = "The card information is already registered."
	we[TOKEN_NOT_FOUND_ERROR] = "Token not found"
	we[TOKEN_CREATION_ERROR] = "Cannot create token"

	return WebStatus{we: we}
}

func GetWebResponse(errorType WebStatusErrorCode) webmodel.WebResponse {
	return def.GetWebResponse(errorType)
}

func (w WebStatus) GetWebResponse(errorType WebStatusErrorCode) webmodel.WebResponse {
	wr := webmodel.WebResponse{}
	wr.StatusCode = string(errorType)
	wr.StatusDesc = w.we[errorType]
	return wr
}
