package webmodel

type WebResponse struct {
	StatusCode string `json:"status_code"`
	StatusDesc string `json:"status_desc"`
	Data       interface {
	} `json:"data,omitempty"`
}
