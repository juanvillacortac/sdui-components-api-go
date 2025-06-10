package radiobuttonitem

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type RadioButtonItemTemplate struct {
	Checked              bool           `json:"checked"`
	ID                   string         `json:"id"`
	InteractiveTextField map[string]any `json:"interactiveTextField,omitempty"`
	Subtitle             *struct {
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
	Type string `json:"type"`
}

func (radiobuttonitem RadioButtonItemTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(radiobuttonitem)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewRadioButtonItemTemplateFromMap(data map[string]any) RadioButtonItemTemplate {
	var radiobuttonitem RadioButtonItemTemplate
	if err := dynpages.UnmarshalMap(data, &radiobuttonitem); err != nil {
		return RadioButtonItemTemplate{}
	}
	return radiobuttonitem
}
