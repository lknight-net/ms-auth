package response

type OkResponse struct {
	Success     bool `json:"success"`
	Description any  `json:"description"`
}

func NewOkResponse(description any) *OkResponse {
	return &OkResponse{
		Success:     true,
		Description: description,
	}
}
