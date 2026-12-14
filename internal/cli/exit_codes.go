package cli

type exitCodes struct {
	Success int `json:"success"`
	Failure int `json:"failure"`
	Usage   int `json:"usage"`
}
