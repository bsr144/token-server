package tokendb

import (
	"code.asaba.co.id/finpoint/lib/config"
)

const (
	CONFIG_FILENAME    string = "token.hcl"
	TOKEN_DB_NAME_CKEY string = "token-db-name"
)

var (
	TOKEN_DB_NAME_CI config.ConfigItem = config.ConfigItem{
		Filename:     CONFIG_FILENAME,
		Key:          TOKEN_DB_NAME_CKEY,
		DefaultValue: "mctokendb",
		ValueMode:    config.Normal,
	}
)
