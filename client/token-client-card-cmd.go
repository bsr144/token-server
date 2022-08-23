package tokenclient

import (
	. "code.asaba.co.id/finpoint/lib/builtin"
	restmodel "code.asaba.co.id/finpoint/lib/rest/model"

	"code.asaba.co.id/finpoint/lib/args"
)

var (
	tokenCreateCommand *args.CmdLine
	tokenGetCommand    *args.CmdLine
	tokenGettCommand   *args.CmdLine
)

func (rc *TokenClient) RegisterCardSubCommand() {
	tokenCreateCommand = args.NewCmdLine("create", "Create a card token info")
	tokenCreateCommand.RunCommand = rc.RunCreateTokenCommand

	tokenGetCommand = args.NewCmdLine("get", "Get a tokenized card info")
	tokenGetCommand.RunCommand = rc.RunGetTokenCommand

	tokenGettCommand = args.NewCmdLine("delete", "Delete a tokenized card info")
	tokenGettCommand.RunCommand = rc.RunDeleteTokenCommand

}

func (tc *TokenClient) RunCreateTokenCommand() error {
	var err error
	partyCode, contextCode, cardURI := "", "", ""
	err = Input("party code", &partyCode, false)
	err = Input("context code (can be null)", &contextCode, false)
	err = Input("card URI", &cardURI, false)

	var resp restmodel.RestResponse
	err, resp = tc.CreateCardToken(partyCode, contextCode, cardURI, "client")

	if resp.Data != nil {
		card := resp.Data.(map[string]interface{})
		Info("Card token: %v", card["card_token"])
	}

	return err
}

func (tc *TokenClient) RunGetTokenCommand() error {
	var err error
	partyCode, contextCode, cardToken := "", "", ""
	err = Input("party code", &partyCode, false)
	err = Input("context code (can be null)", &contextCode, false)
	err = Input("card token", &cardToken, false)

	var resp restmodel.RestResponse
	err, resp = tc.QueryCardToken(partyCode, contextCode, cardToken, "client")

	if resp.Data != nil {
		card := resp.Data.(map[string]interface{})
		Info("Card URI: %v", card["card_uri"])
	}

	return err
}

func (tc *TokenClient) RunDeleteTokenCommand() error {
	var err error
	partyCode, contextCode, cardToken := "", "", ""
	err = Input("party code", &partyCode, false)
	err = Input("context code (can be null)", &contextCode, false)
	err = Input("card token", &cardToken, false)

	var resp restmodel.RestResponse
	err, resp = tc.DeleteCardToken(partyCode, contextCode, cardToken, "client")

	if resp.Data != nil {
		card := resp.Data.(map[string]interface{})
		Info("Card token: %v deleted\n", card["card_token"])
	}

	return err
}
