package currencytextfield

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type CurrencyTextFieldTemplate struct {
	CustomBorderColor *string `json:"customBorderColor,omitempty"`
	ErrorLabel        struct {
		Meta struct {
			Text       string `json:"text"`
			TextColor  string `json:"textColor"`
			TextSize   int    `json:"textSize"`
			WeightFont string `json:"weightFont"`
		} `json:"meta"`
	} `json:"errorLabel"`
	ID           string `json:"id"`
	IsEnable     bool   `json:"isEnable"`
	KeyboardType string `json:"keyboardType"`
	MaxLength    int    `json:"maxLength"`
	MinLength    int    `json:"minLength"`
	Required     bool   `json:"required"`
	TextField    struct {
		Meta struct {
			Text       string `json:"text"`
			TextColor  string `json:"textColor"`
			TextSize   int    `json:"textSize"`
			WeightFont string `json:"weightFont"`
		} `json:"meta"`
		PlaceHolder struct {
			Meta struct {
				Text       string `json:"text"`
				TextColor  string `json:"textColor"`
				TextSize   int    `json:"textSize"`
				WeightFont string `json:"weightFont"`
			} `json:"meta"`
		} `json:"placeHolder"`
		PrefixText struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"prefixText"`
	} `json:"textField"`
	Title struct {
		Meta struct {
			Text       string `json:"text"`
			TextColor  string `json:"textColor"`
			TextSize   int    `json:"textSize"`
			WeightFont string `json:"weightFont"`
		} `json:"meta"`
	} `json:"title"`
	Type             string `json:"type"`
	SingleValidation []struct {
		ID          string `json:"id"`
		RegexInline string `json:"regexInline,omitempty"`
		Text        string `json:"text"`
	} `json:"singleValidation"`
	BottomSheet map[string]any `json:"bottomSheet,omitempty"`
}

func (currencytextfield CurrencyTextFieldTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(currencytextfield)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewCurrencyTextFieldTemplateFromMap(data map[string]any) CurrencyTextFieldTemplate {
	var currencytextfield CurrencyTextFieldTemplate
	if err := dynpages.UnmarshalMap(data, &currencytextfield); err != nil {
		return CurrencyTextFieldTemplate{}
	}
	return currencytextfield
}
