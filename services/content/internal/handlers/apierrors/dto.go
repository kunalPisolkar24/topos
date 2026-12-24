package apierrors

type restErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
