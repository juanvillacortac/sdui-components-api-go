package radiobuttongroup

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type RadioButtonGroupTemplate struct {
	BottomSheet map[string]any `json:"bottomSheet,omitempty"`
	ID          string         `json:"id"`
	Options     []struct {
		ID    string `json:"id"`
		Label struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"label"`
	} `json:"options"`
	Required      bool    `json:"required"`
	SelectedValue *string `json:"selectedValue,omitempty"`
	Title         struct {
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

func (radiobuttongroup RadioButtonGroupTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(radiobuttongroup)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewRadioButtonGroupTemplateFromMap(data map[string]any) RadioButtonGroupTemplate {
	var radiobuttongroup RadioButtonGroupTemplate
	if err := dynpages.UnmarshalMap(data, &radiobuttongroup); err != nil {
		return RadioButtonGroupTemplate{}
	}
	return radiobuttongroup
}
