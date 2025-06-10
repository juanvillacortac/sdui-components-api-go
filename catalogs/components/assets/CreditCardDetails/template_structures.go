package creditcarddetails

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type CreditCardDetailsTemplate struct {
	CardDetails [][]struct {
		Description struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"description"`
		Title struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"title"`
	} `json:"cardDetails"`
	CardImage string `json:"cardImage"`
	ID        string `json:"id"`
	Type      string `json:"type"`
}

func (creditcarddetails CreditCardDetailsTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(creditcarddetails)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewCreditCardDetailsTemplateFromMap(data map[string]any) CreditCardDetailsTemplate {
	var creditcarddetails CreditCardDetailsTemplate
	if err := dynpages.UnmarshalMap(data, &creditcarddetails); err != nil {
		return CreditCardDetailsTemplate{}
	}
	return creditcarddetails
}
