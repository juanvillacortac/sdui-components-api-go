package labelicon

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type LabelIconTemplate struct {
	ID        string `json:"id"`
	LabelIcon struct {
		PaddingLeft  int `json:"paddingLeft,omitempty"`
		PaddingRight int `json:"paddingRight,omitempty"`
		Icon         struct {
			Meta struct {
				ForegroundColor string `json:"foregroundColor"`
				Gravity         string `json:"gravity"`
				Icon            string `json:"icon"`
			} `json:"meta"`
		} `json:"icon"`
		Label struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"label"`
	} `json:"labelIcon"`
	Type string `json:"type"`
}

func (labelicon LabelIconTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(labelicon)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewLabelIconTemplateFromMap(data map[string]any) LabelIconTemplate {
	var labelicon LabelIconTemplate
	if err := dynpages.UnmarshalMap(data, &labelicon); err != nil {
		return LabelIconTemplate{}
	}
	return labelicon
}
