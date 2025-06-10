package textfieldoptioncard

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type TextFieldOptionCardTemplate struct {
	ID       string `json:"id"`
	IsEnable bool   `json:"isEnable"`
	Required bool   `json:"required"`
	Subtitle *struct {
		Meta struct {
			Text          string `json:"text"`
			TextAlignment string `json:"textAlignment"`
			TextColor     string `json:"textColor"`
			TextSize      int    `json:"textSize"`
			WeightFont    string `json:"weightFont"`
		} `json:"meta"`
	} `json:"subtitle,omitempty"`
	Title struct {
		Meta struct {
			Text          string `json:"text"`
			TextAlignment string `json:"textAlignment"`
			TextColor     string `json:"textColor"`
			TextSize      int    `json:"textSize"`
			WeightFont    string `json:"weightFont"`
		} `json:"meta"`
	} `json:"title"`
	HelpIcon             *HelpMeta      `json:"helpIcon,omitempty"`
	InteractiveTextField map[string]any `json:"interactiveTextField,omitempty"`
	Type                 string         `json:"type"`
}

func (textfieldoptioncard TextFieldOptionCardTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(textfieldoptioncard)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewTextFieldOptionCardTemplateFromMap(data map[string]any) TextFieldOptionCardTemplate {
	var textfieldoptioncard TextFieldOptionCardTemplate
	if err := dynpages.UnmarshalMap(data, &textfieldoptioncard); err != nil {
		return TextFieldOptionCardTemplate{}
	}
	return textfieldoptioncard
}
