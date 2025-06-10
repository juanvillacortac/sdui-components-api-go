package textfield

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type TextfieldTemplate struct {
	ID           string `json:"id"`
	IsEnable     bool   `json:"isEnable"`
	KeyboardType string `json:"keyboardType"`
	MaxLength    int    `json:"maxLength"`
	MinLength    int    `json:"minLength"`
	Regex        string `json:"regex"`
	RegexInline  string `json:"regexInline"`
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
	} `json:"textField"`
	Type string `json:"type"`
}

func (textfield TextfieldTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(textfield)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewTextfieldTemplateFromMap(data map[string]any) TextfieldTemplate {
	var textfield TextfieldTemplate
	if err := dynpages.UnmarshalMap(data, &textfield); err != nil {
		return TextfieldTemplate{}
	}
	return textfield
}
