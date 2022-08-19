package tokenconstant

import (
	"code.asaba.co.id/finpoint/lib/rest"
)

const (
	DB_CONNECTION_IS_NOT_VALID rest.RestStatusErrorCode = "TOK-00040"
	DUPLICATE_CARD_INFO        rest.RestStatusErrorCode = "TOK-00050"
	TOKEN_NOT_FOUND_ERROR      rest.RestStatusErrorCode = "TOK-00052"
	TOKEN_CREATION_ERROR       rest.RestStatusErrorCode = "TOK-00054"

	TOKEN_APP_NAME    string = "Tokenization App"
	TOKEN_APP_VERSION string = "v1.0.8.6"

	ROOT_ENDPOINT   string = "/"
	STATUS_ENDPOINT string = "/status"
	UNSEAL_ENDPOINT string = "/unseal"

	VAULT_UNSEAL_ENDPOINT string = "/vault/unseal"
	VAULT_TOKEN_ENDPOINT  string = "/vault/token"

	CREATE_TOKEN_ENDPOINT string = "/token/create"
	GET_TOKEN_ENDPOINT    string = "/token/get"
	DEL_TOKEN_ENDPOINT    string = "/token/delete"

	ENCRYPT_CONFIG_ENDPOINT string = "/config/encrypt"
)

func init() {
	rest.RegisterRestResponse(DUPLICATE_CARD_INFO, "The card information is already registered.")
	rest.RegisterRestResponse(TOKEN_NOT_FOUND_ERROR, "Token not found")
	rest.RegisterRestResponse(TOKEN_CREATION_ERROR, "Cannot create token")
}
