package model

type TokenUnsealRequest struct {
	VaultUnsealKey string `json:"vault_unseal_key"`
	UnsealKey      string `json:"unseal_key"`
	UserToken      string `json:"user_token"`
	AdminToken     string `json:"admin_token"`
}
