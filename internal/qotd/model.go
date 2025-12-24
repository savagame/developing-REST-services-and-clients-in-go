package qotd

type GetReq struct {
	Author string `json:"author"`
}

type GetResp struct {
	Quote string `json:"quote,omitempty"`
	Error string `json:"error,omitempty"`
}
