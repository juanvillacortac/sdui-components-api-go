package checkboxlist

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type CheckboxListTemplate struct {
	CheckboxList []any  `json:"checkboxList"`
	ID           string `json:"id"`
	Required     bool   `json:"required"`
	Title        struct {
		Meta struct {
			Text          string `json:"text"`
			TextAlignment string `json:"textAlignment"`
			TextColor     string `json:"textColor"`
			TextSize      int    `json:"textSize"`
			WeightFont    string `json:"weightFont"`
		} `json:"meta"`
	} `json:"title"`
	Type string `json:"type"`
}

func (checkboxlist CheckboxListTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(checkboxlist)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewCheckboxListTemplateFromMap(data map[string]any) CheckboxListTemplate {
	var checkboxlist CheckboxListTemplate
	if err := dynpages.UnmarshalMap(data, &checkboxlist); err != nil {
		return CheckboxListTemplate{}
	}
	return checkboxlist
}
