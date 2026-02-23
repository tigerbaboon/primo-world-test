package response

type SwagResponse struct {
	Successful bool   `json:"successful"`
	ErrorCode  string `json:"error_code"`
	Data       any    `json:"data,omitempty"`
}

type SwagEmptyResponse struct {
	Successful bool   `json:"successful"`
	ErrorCode  string `json:"error_code"`
}
