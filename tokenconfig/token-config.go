package tokenconfig

import (
	"codes.asaba.co.id/finpoint/lib/config"
	configmanager "codes.asaba.co.id/finpoint/lib/config/manager"
)

type ConfigItemMap map[string]config.ConfigItem

const (
	TOKEN_CONFIG_DIR_CKEY  string = "config-dir"
	TOKEN_CONFIG_DIR       string = "./config"
	TOKEN_CONFIG_FILE_NAME string = "token.hcl"

	TOKEN_SECURE_CKEY string = "token-secure"

	TOKEN_CERT_CONFIG_FILENAME_CKEY string = "token-cert-config-file"
	TOKEN_CERT_CONFIG_FILENAME      string = "./config/cert.hcl"

	TOKEN_SERVER_LISTEN_CKEY string = "token-server-port"
	TOKEN_SERVER_LISTEN      string = ":8443"

	TOKEN_SERVER_ADDRESS      string = "https://localhost:8443"
	TOKEN_SERVER_ADDRESS_CKEY string = "token-server-address"
	TOKEN_LOG_FILE_CKEY       string = "log-file"

	CA_CERT_FILE_CKEY string = "ca-cert-file"
	CA_CERT_FILE      string = "./cert/ca.crt"

	CLIENT_CERT_FILE_CKEY string = "client-cert-file"
	CLIENT_CERT_FILE      string = "./cert/client.crt"

	CLIENT_KEY_FILE_CKEY string = "client-key-file"
	CLIENT_KEY_FILE      string = "./cert/client-key.pem"

	SERVER_CERT_FILE_CKEY string = "server-cert-file"
	SERVER_CERT_FILE      string = "./cert/server.crt"

	SERVER_KEY_FILE_CKEY string = "server-key-file"
	SERVER_KEY_FILE      string = "./cert/server-key.pem"
)

var (
	TOKEN_CONFIG_DIR_CI config.ConfigItem = config.ConfigItem{
		Filename:     TOKEN_CONFIG_FILE_NAME,
		Key:          TOKEN_CONFIG_DIR_CKEY,
		DefaultValue: TOKEN_CONFIG_DIR,
		ValueMode:    config.Normal,
	}

	TOKEN_SERVER_LISTEN_CI config.ConfigItem = config.ConfigItem{
		Filename:     TOKEN_CONFIG_FILE_NAME,
		Key:          TOKEN_SERVER_LISTEN_CKEY,
		DefaultValue: TOKEN_SERVER_LISTEN,
		ValueMode:    config.Normal,
	}

	TOKEN_CERT_CONFIG_FILENAME_CI config.ConfigItem = config.ConfigItem{
		Filename:     TOKEN_CONFIG_FILE_NAME,
		Key:          TOKEN_CERT_CONFIG_FILENAME_CKEY,
		DefaultValue: TOKEN_CERT_CONFIG_FILENAME,
		ValueMode:    config.Normal,
	}

	TOKEN_SERVER_ADDRESS_CI config.ConfigItem = config.ConfigItem{
		Filename:     TOKEN_CONFIG_FILE_NAME,
		Key:          TOKEN_SERVER_ADDRESS_CKEY,
		DefaultValue: TOKEN_SERVER_ADDRESS,
		ValueMode:    config.Normal,
	}

	TOKEN_SERVER_LOG_FILE_CI config.ConfigItem = config.ConfigItem{
		Filename:     TOKEN_CONFIG_FILE_NAME,
		Key:          TOKEN_LOG_FILE_CKEY,
		DefaultValue: "./logs/token-server.log",
		ValueMode:    config.Normal,
	}

	TOKEN_CLIENT_LOG_FILE_CI config.ConfigItem = config.ConfigItem{
		Filename:     TOKEN_CONFIG_FILE_NAME,
		Key:          TOKEN_LOG_FILE_CKEY,
		DefaultValue: "./logs/token-client.log",
		ValueMode:    config.Normal,
	}

	TOKEN_SECURE_CI config.ConfigItem = config.ConfigItem{
		Filename:     TOKEN_CONFIG_FILE_NAME,
		Key:          TOKEN_SECURE_CKEY,
		DefaultValue: "yes",
		ValueMode:    config.Normal,
	}

	CA_CERT_FILE_CI config.ConfigItem = config.ConfigItem{
		Filename:     TOKEN_CONFIG_FILE_NAME,
		Key:          CA_CERT_FILE_CKEY,
		DefaultValue: CA_CERT_FILE,
		ValueMode:    config.Normal,
	}

	CLIENT_CERT_FILE_CI config.ConfigItem = config.ConfigItem{
		Filename:     TOKEN_CONFIG_FILE_NAME,
		Key:          CLIENT_CERT_FILE_CKEY,
		DefaultValue: CLIENT_CERT_FILE,
		ValueMode:    config.Normal,
	}

	CLIENT_KEY_FILE_CI config.ConfigItem = config.ConfigItem{
		Filename:     TOKEN_CONFIG_FILE_NAME,
		Key:          CLIENT_KEY_FILE_CKEY,
		DefaultValue: CLIENT_KEY_FILE,
		ValueMode:    config.Normal,
	}

	SERVER_CERT_FILE_CI config.ConfigItem = config.ConfigItem{
		Filename:     TOKEN_CONFIG_FILE_NAME,
		Key:          SERVER_CERT_FILE_CKEY,
		DefaultValue: SERVER_CERT_FILE,
		ValueMode:    config.Normal,
	}

	SERVER_KEY_FILE_CI config.ConfigItem = config.ConfigItem{
		Filename:     TOKEN_CONFIG_FILE_NAME,
		Key:          SERVER_KEY_FILE_CKEY,
		DefaultValue: SERVER_KEY_FILE,
		ValueMode:    config.Normal,
	}
)

func init() {
	configmanager.RegisterConfigItem(TOKEN_CONFIG_DIR_CI)
	configmanager.RegisterConfigItem(TOKEN_SERVER_ADDRESS_CI)
	configmanager.RegisterConfigItem(TOKEN_CERT_CONFIG_FILENAME_CI)

	// will be set in token-cmd.go, depend on the mode, client or server
	// configmanager.RegisterConfigItem(TOKEN_SERVER_LOG_FILE_CI)

	configmanager.RegisterConfigItem(TOKEN_SECURE_CI)
	configmanager.RegisterConfigItem(CA_CERT_FILE_CI)
	configmanager.RegisterConfigItem(SERVER_CERT_FILE_CI)
	configmanager.RegisterConfigItem(SERVER_KEY_FILE_CI)
	configmanager.RegisterConfigItem(CLIENT_CERT_FILE_CI)
	configmanager.RegisterConfigItem(CLIENT_KEY_FILE_CI)
}
