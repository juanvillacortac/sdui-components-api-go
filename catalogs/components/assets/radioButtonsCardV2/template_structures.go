package radiobuttonscardv2

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type RadioButtonsCardV2Template struct {
	CardContent struct {
		Icon *struct {
			Meta struct {
				ForegroundColor string `json:"foregroundColor"`
				Icon            string `json:"icon"`
			} `json:"meta"`
		} `json:"icon,omitempty"`
		BottomSheet *struct {
			Content []any `json:"content"`
			Title   struct {
				Meta struct {
					Text          string `json:"text"`
					TextAlignment string `json:"textAlignment"`
					TextColor     string `json:"textColor"`
					TextSize      int    `json:"textSize"`
					WeightFont    string `json:"weightFont"`
				} `json:"meta"`
			} `json:"title"`
		} `json:"bottomSheet,omitempty"`
		LabelList *struct {
			Labels      []any  `json:"labels"`
			Symbol      string `json:"symbol"`
			SymbolColor string `json:"symbolColor"`
		} `json:"labelList,omitempty"`
		Options []any `json:"options"`
		Title   struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"title"`
	} `json:"cardContent"`
	ID       string `json:"id"`
	Required bool   `json:"required"`
	Type     string `json:"type"`
}

func (radiobuttonscardv2 RadioButtonsCardV2Template) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(radiobuttonscardv2)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewRadioButtonsCardV2TemplateFromMap(data map[string]any) RadioButtonsCardV2Template {
	var radiobuttonscardv2 RadioButtonsCardV2Template
	if err := dynpages.UnmarshalMap(data, &radiobuttonscardv2); err != nil {
		return RadioButtonsCardV2Template{}
	}
	return radiobuttonscardv2
}
