package tokenserver

import (
	. "code.asaba.co.id/finpoint/lib/builtin"

	"code.asaba.co.id/finpoint/lib/args"
	tokenclient "code.asaba.co.id/mc/token/client"
	webmodel "code.asaba.co.id/mc/token/model/web"
)

var (
	tokenCreateCommand *args.CmdLine
	tokenGetCommand    *args.CmdLine
	tokenGettCommand   *args.CmdLine
)

func (ts *TokenServer) RegisterCardSubCommand() {
	tokenCreateCommand = args.NewCmdLine("create", "Create a card token info")
	tokenCreateCommand.RunCommand = ts.RunCreateTokenCommand

	tokenGetCommand = args.NewCmdLine("get", "Get a tokenized card info")
	tokenGetCommand.RunCommand = ts.RunGetTokenCommand

	tokenGettCommand = args.NewCmdLine("delete", "Delete a tokenized card info")
	tokenGettCommand.RunCommand = ts.RunDeleteTokenCommand

}

func (ts *TokenServer) RunCreateTokenCommand() error {
	var err error
	partyCode, contextCode, cardURI := "", "", ""
	err = Input("party code", &partyCode, false)
	err = Input("context code (can be null)", &contextCode, false)
	err = Input("card URI", &cardURI, false)

	var resp webmodel.WebResponse
	err, resp = tokenclient.CreateCardToken(partyCode, contextCode, cardURI, "client")

	if resp.Data != nil {
		card := resp.Data.(map[string]interface{})
		Info("Card token: %v", card["card_token"])
	}

	return err
}

func (ts *TokenServer) RunGetTokenCommand() error {
	var err error
	partyCode, contextCode, cardToken := "", "", ""
	err = Input("party code", &partyCode, false)
	err = Input("context code (can be null)", &contextCode, false)
	err = Input("card token", &cardToken, false)

	var resp webmodel.WebResponse
	err, resp = tokenclient.QueryCardToken(partyCode, contextCode, cardToken, "client")

	if resp.Data != nil {
		card := resp.Data.(map[string]interface{})
		Info("Card URI: %v", card["card_uri"])
	}

	return err
}

func (ts *TokenServer) RunDeleteTokenCommand() error {
	var err error
	partyCode, contextCode, cardToken := "", "", ""
	err = Input("party code", &partyCode, false)
	err = Input("context code (can be null)", &contextCode, false)
	err = Input("card token", &cardToken, false)

	var resp webmodel.WebResponse
	err, resp = tokenclient.DeleteCardToken(partyCode, contextCode, cardToken, "client")

	if resp.Data != nil {
		card := resp.Data.(map[string]interface{})
		Info("Card token: %v deleted\n", card["card_token"])
	}

	return err
}
