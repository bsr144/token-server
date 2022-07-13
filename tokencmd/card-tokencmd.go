package tokencmd

import (
	. "codes.asaba.co.id/finpoint/lib/builtin"

	"codes.asaba.co.id/finpoint/lib/args"
	webmodel "codes.asaba.co.id/mc/token/model/web"
	"codes.asaba.co.id/mc/token/tokencl"
)

var (
	tokenCreateCommand *args.CmdLine
	tokenGetCommand    *args.CmdLine
	tokenGettCommand   *args.CmdLine
)

func init() {
	tokenCreateCommand = args.NewCmdLine("create", "Create a card token info")
	tokenCreateCommand.RunCommand = RunCreateTokenCommand

	tokenGetCommand = args.NewCmdLine("get", "Get a tokenized card info")
	tokenGetCommand.RunCommand = RunGetTokenCommand

	tokenGettCommand = args.NewCmdLine("delete", "Delete a tokenized card info")
	tokenGettCommand.RunCommand = RunDeleteTokenCommand

}

func RunCreateTokenCommand() error {
	var err error
	tokencl.Init()
	partyCode, contextCode, cardURI := "", "", ""
	err = Input("party code", &partyCode, false)
	err = Input("context code (can be null)", &contextCode, false)
	err = Input("card URI", &cardURI, false)

	var resp webmodel.WebResponse
	err, resp = tokencl.CreateCardToken(partyCode, contextCode, cardURI, "client")

	if resp.Data != nil {
		card := resp.Data.(map[string]interface{})
		Info("Card token: %v", card["card_token"])
	}

	return err
}

func RunGetTokenCommand() error {
	var err error
	tokencl.Init()
	partyCode, contextCode, cardToken := "", "", ""
	err = Input("party code", &partyCode, false)
	err = Input("context code (can be null)", &contextCode, false)
	err = Input("card token", &cardToken, false)

	var resp webmodel.WebResponse
	err, resp = tokencl.QueryCardToken(partyCode, contextCode, cardToken, "client")

	if resp.Data != nil {
		card := resp.Data.(map[string]interface{})
		Info("Card URI: %v", card["card_uri"])
	}

	return err
}

func RunDeleteTokenCommand() error {
	var err error
	tokencl.Init()
	partyCode, contextCode, cardToken := "", "", ""
	err = Input("party code", &partyCode, false)
	err = Input("context code (can be null)", &contextCode, false)
	err = Input("card token", &cardToken, false)

	var resp webmodel.WebResponse
	err, resp = tokencl.DeleteCardToken(partyCode, contextCode, cardToken, "client")

	if resp.Data != nil {
		card := resp.Data.(map[string]interface{})
		Info("Card token: %v deleted\n", card["card_token"])
	}

	return err
}
