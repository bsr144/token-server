package tokenclient

import (
	"code.asaba.co.id/finpoint/lib/rest"
	tokenconstant "code.asaba.co.id/mc/token/v2/constant"
)

var (
	CREATE_TOKEN_ENDPOINT_RU rest.RestURL = rest.RestURL{
		Endpoint: tokenconstant.CREATE_TOKEN_ENDPOINT,
		Method:   rest.PostRequestMethod,
	}

	GET_TOKEN_ENDPOINT_RU rest.RestURL = rest.RestURL{
		Endpoint: tokenconstant.GET_TOKEN_ENDPOINT,
		Method:   rest.PostRequestMethod,
	}

	DEL_TOKEN_ENDPOINT_RU rest.RestURL = rest.RestURL{
		Endpoint: tokenconstant.DEL_TOKEN_ENDPOINT,
		Method:   rest.PostRequestMethod,
	}
)
