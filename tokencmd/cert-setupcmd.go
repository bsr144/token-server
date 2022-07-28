package tokencmd

import (
	"crypto/tls"
	"log"
	"net"
	"net/url"
	"path"
	"strings"

	"code.asaba.co.id/finpoint/lib/args"
	. "code.asaba.co.id/finpoint/lib/builtin"
	configmanager "code.asaba.co.id/finpoint/lib/config/manager"
	"code.asaba.co.id/finpoint/lib/crypto"
	"code.asaba.co.id/finpoint/lib/model"
	"code.asaba.co.id/mc/token/tokenconfig"
)

const (
	CERT_CONFIG_FILE_NAME string = "./config/cert.hcl"

	CERT_DIR_CKEY      string = "cert-dir"
	CERT_VALID_IP_CKEY string = "valid-cert-ips"
	CERT_COUNTRY_CKEY  string = "cert-country"

	CERT_CA_ORG_NAME_CKEY     string = "cert-ca-org-name"
	CERT_CA_ORG_UNIT_CKEY     string = "cert-ca-org-unit"
	CERT_CA_STREET_ADDR_CKEY  string = "cert-ca-street-address"
	CERT_CA_POSTAL_CODE_CKEY  string = "cert-ca-postal-code"
	CERT_CA_FILENAME_CKEY     string = "cert-ca-cert-filename"
	CERT_CA_KEY_FILENAME_CKEY string = "cert-ca-key-filename"
	CERT_CA_DOMAIN_CKYE       string = "cert-ca-domain"

	CERT_SERVER_ORG_NAME_CKEY     string = "cert-server-org-name"
	CERT_SERVER_ORG_UNIT_CKEY     string = "cert-server-org-unit"
	CERT_SERVER_STREET_ADDR_CKEY  string = "cert-server-street-address"
	CERT_SERVER_POSTAL_CODE_CKEY  string = "cert-server-postal-code"
	CERT_SERVER_FILENAME_CKEY     string = "cert-server-cert-filename"
	CERT_SERVER_KEY_FILENAME_CKEY string = "cert-server-key-filename"
	CERT_SERVER_DOMAIN_CKEY       string = "cert-server-domain"

	CERT_VAULT_ORG_NAME_CKEY     string = "cert-vault-org-name"
	CERT_VAULT_ORG_UNIT_CKEY     string = "cert-vault-org-unit"
	CERT_VAULT_STREET_ADDR_CKEY  string = "cert-vault-street-address"
	CERT_VAULT_POSTAL_CODE_CKEY  string = "cert-vault-postal-code"
	CERT_VAULT_FILENAME_CKEY     string = "cert-vault-cert-filename"
	CERT_VAULT_KEY_FILENAME_CKEY string = "cert-vault-key-filename"
	CERT_VAULT_DOMAIN_CKEY       string = "cert-vault-domain"

	CERT_CLIENT_ORG_NAME_CKEY     string = "cert-client-org-name"
	CERT_CLIENT_ORG_UNIT_CKEY     string = "cert-client-org-unit"
	CERT_CLIENT_STREET_ADDR_CKEY  string = "cert-client-street-address"
	CERT_CLIENT_POSTAL_CODE_CKEY  string = "cert-client-postal-code"
	CERT_CLIENT_FILENAME_CKEY     string = "cert-client-cert-filename"
	CERT_CLIENT_KEY_FILENAME_CKEY string = "cert-client-key-filename"
	CERT_CLIENT_DOMAIN_CKEY       string = "cert-client-domain"
)

var (
	certCommand      *args.CmdLine
	setupCertCommand *args.CmdLine
)

func init() {
	certCommand = args.NewCmdLine("cert", "Setup certificate files")
	setupCertCommand = args.NewSubCmdLine(certCommand, "setup", "Setup CA, Server, Vault, and Client certificates")
	setupCertCommand.RunCommand = RunSetupCertCommand

}

func RunSetupCertCommand() error {
	var err error

	IPAddresses := []net.IP{
		net.IPv4(127, 0, 0, 1),
		net.IPv6loopback}

	certConfigFile := args.GetCmdFlagValue(tokenconfig.TOKEN_CERT_CONFIG_FILENAME_CKEY)
	Debug("The process using %s config file to setup certificate.", certConfigFile)
	configmanager.ParseConfigFiles(certConfigFile)
	strIps := configmanager.GetConfigValue(CERT_VALID_IP_CKEY).(string)
	IPAddresses = parseIPAddress(strIps, IPAddresses)

	certDir := configmanager.GetConfigValue(CERT_DIR_CKEY).(string)

	country := configmanager.GetConfigValue(CERT_COUNTRY_CKEY).(string)

	caOrgName := configmanager.GetConfigValue(CERT_CA_ORG_NAME_CKEY).(string)
	caOrgUnit := configmanager.GetConfigValue(CERT_CA_ORG_UNIT_CKEY).(string)
	caAddress := configmanager.GetConfigValue(CERT_CA_STREET_ADDR_CKEY).(string)
	caPostal := configmanager.GetConfigValue(CERT_CA_POSTAL_CODE_CKEY).(string)

	caDomain := configmanager.GetConfigValue(CERT_CA_DOMAIN_CKYE).(string)

	dnsNames := []string{"*"}

	ca := model.CertIdentity{
		Country:            country,
		Organization:       caOrgName,
		OrganizationalUnit: caOrgUnit,
		StreetAddress:      caAddress,
		CommonName:         "*",
		PostalCode:         caPostal,
		DNSNames:           append(dnsNames, caDomain),
		IPAddresses:        IPAddresses,
		EmailAddresses:     []string{},
		URIs:               []*url.URL{},
	}

	CACertBytes, CAkeyBytes, err := crypto.CreateCertificatePairs(ca, crypto.CA_CERTIFICATE_TYPE, nil, nil)
	caCertFilename := configmanager.GetConfigValue(CERT_CA_FILENAME_CKEY).(string)
	caKeyFilename := configmanager.GetConfigValue(CERT_CA_KEY_FILENAME_CKEY).(string)
	if err != nil {
		log.Println(err)
	} else {
		caCertFilename = path.Join(certDir, caCertFilename)
		caKeyFilename = path.Join(certDir, caKeyFilename)

		crypto.SaveToFile(caCertFilename, CACertBytes)
		crypto.SaveToFile(caKeyFilename, CAkeyBytes)
	}

	CAcert, err := crypto.ReadPEMCertificateFile(caCertFilename)
	if err != nil {
		log.Println(err.Error())
	}

	CAPrivKey, err := crypto.ReadPrivateKeyFile(caKeyFilename)
	if err != nil {
		log.Println(err.Error())
	}

	serverOrgName := configmanager.GetConfigValue(CERT_SERVER_ORG_NAME_CKEY).(string)
	serverOrgUnit := configmanager.GetConfigValue(CERT_SERVER_ORG_UNIT_CKEY).(string)
	serverAddress := configmanager.GetConfigValue(CERT_SERVER_STREET_ADDR_CKEY).(string)
	serverPostal := configmanager.GetConfigValue(CERT_SERVER_POSTAL_CODE_CKEY).(string)
	serverDomain := configmanager.GetConfigValue(CERT_SERVER_DOMAIN_CKEY).(string)

	server := model.CertIdentity{
		Country:            country,
		Organization:       serverOrgName,
		OrganizationalUnit: serverOrgUnit,
		StreetAddress:      serverAddress,
		CommonName:         "*",
		PostalCode:         serverPostal,
		DNSNames:           append(dnsNames, serverDomain),
		IPAddresses:        IPAddresses,
		EmailAddresses:     []string{},
		URIs:               []*url.URL{},
	}

	serverCertBytes, serverkeyBytes, err := crypto.CreateCertificatePairs(server, crypto.SERVER_CERTIFICATE_TYPE, CAcert, CAPrivKey)

	if err != nil {
		println("Error while creating server certificate: ", err.Error())
		return err
	}

	serverFilename := configmanager.GetConfigValue(CERT_SERVER_FILENAME_CKEY).(string)
	serverKeyFilename := configmanager.GetConfigValue(CERT_SERVER_KEY_FILENAME_CKEY).(string)

	serverFilename = path.Join(certDir, serverFilename)
	serverKeyFilename = path.Join(certDir, serverKeyFilename)
	crypto.SaveToFile(serverFilename, serverCertBytes)
	crypto.SaveToFile(serverKeyFilename, serverkeyBytes)

	_, err = tls.LoadX509KeyPair(serverFilename, serverKeyFilename)
	if err != nil {
		log.Println(err.Error())
	}

	vaultOrgName := configmanager.GetConfigValue(CERT_VAULT_ORG_NAME_CKEY).(string)
	vaultOrgUnit := configmanager.GetConfigValue(CERT_VAULT_ORG_UNIT_CKEY).(string)
	vaultAddress := configmanager.GetConfigValue(CERT_VAULT_STREET_ADDR_CKEY).(string)
	vaultPostal := configmanager.GetConfigValue(CERT_VAULT_POSTAL_CODE_CKEY).(string)
	vaultDomain := configmanager.GetConfigValue(CERT_VAULT_DOMAIN_CKEY).(string)

	vault := model.CertIdentity{
		Country:            country,
		Organization:       vaultOrgName,
		OrganizationalUnit: vaultOrgUnit,
		StreetAddress:      vaultAddress,
		CommonName:         "*",
		PostalCode:         vaultPostal,
		DNSNames:           append(dnsNames, vaultDomain),
		IPAddresses:        IPAddresses,
		EmailAddresses:     []string{},
		URIs:               []*url.URL{},
	}

	vaultCertBytes, vaultkeyBytes, err := crypto.CreateCertificatePairs(vault, crypto.SERVER_CERTIFICATE_TYPE, CAcert, CAPrivKey)

	vaultFilename := configmanager.GetConfigValue(CERT_VAULT_FILENAME_CKEY).(string)
	vaultKeyFilename := configmanager.GetConfigValue(CERT_VAULT_KEY_FILENAME_CKEY).(string)

	vaultFilename = path.Join(certDir, vaultFilename)
	vaultKeyFilename = path.Join(certDir, vaultKeyFilename)

	crypto.SaveToFile(vaultFilename, vaultCertBytes)
	crypto.SaveToFile(vaultKeyFilename, vaultkeyBytes)

	_, err = tls.LoadX509KeyPair(vaultFilename, vaultKeyFilename)
	if err != nil {
		log.Println(err.Error())
		return err
	}

	clientOrgName := configmanager.GetConfigValue(CERT_CLIENT_ORG_NAME_CKEY).(string)
	clientOrgUnit := configmanager.GetConfigValue(CERT_CLIENT_ORG_UNIT_CKEY).(string)
	clientAddress := configmanager.GetConfigValue(CERT_CLIENT_STREET_ADDR_CKEY).(string)
	clientPostal := configmanager.GetConfigValue(CERT_CLIENT_POSTAL_CODE_CKEY).(string)
	clientDomain := configmanager.GetConfigValue(CERT_CLIENT_DOMAIN_CKEY).(string)

	client := model.CertIdentity{
		Country:            country,
		Organization:       clientOrgName,
		OrganizationalUnit: clientOrgUnit,
		StreetAddress:      clientAddress,
		CommonName:         "*",
		PostalCode:         clientPostal,
		DNSNames:           append(dnsNames, clientDomain),
		IPAddresses:        IPAddresses,
		EmailAddresses:     []string{},
		URIs:               []*url.URL{},
	}

	clientCertBytes, clientkeyBytes, err := crypto.CreateCertificatePairs(client, crypto.SERVER_CERTIFICATE_TYPE, CAcert, CAPrivKey)

	clientFilename := configmanager.GetConfigValue(CERT_CLIENT_FILENAME_CKEY).(string)
	clientKeyFilename := configmanager.GetConfigValue(CERT_CLIENT_KEY_FILENAME_CKEY).(string)

	clientFilename = path.Join(certDir, clientFilename)
	clientKeyFilename = path.Join(certDir, clientKeyFilename)

	crypto.SaveToFile(clientFilename, clientCertBytes)
	crypto.SaveToFile(clientKeyFilename, clientkeyBytes)

	_, err = tls.LoadX509KeyPair(clientFilename, clientKeyFilename)
	if err != nil {
		log.Println(err.Error())
	}
	return err
}

func parseIPAddress(strIps string, IPAddresses []net.IP) []net.IP {
	if strIps != "" {
		ips := strings.Split(strIps, ",")
		for _, ipStr := range ips {
			ipStr = strings.Trim(ipStr, " ")
			ip := net.ParseIP(ipStr)
			if ip == nil {
				println("Error while parsing IP: ", ipStr)
			} else {
				IPAddresses = append(IPAddresses, ip)
			}
		}
	}
	return IPAddresses
}
