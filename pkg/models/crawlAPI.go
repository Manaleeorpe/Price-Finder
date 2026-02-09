package models

type LLMWrapper struct {
	Answer string `json:"answer"`
}

type ProductLLMresult struct {
	ProductName  string `json:"Product_name"`
	ProductPrice int    `json:"Product_price"`
}
