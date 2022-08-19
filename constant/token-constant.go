package constant

const (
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
