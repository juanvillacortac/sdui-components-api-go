package radiobuttonscard

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type RadioButtonsCardTemplate struct {
	Icon *struct {
		Meta struct {
			ForegroundColor string `json:"foregroundColor"`
			Icon            string `json:"icon"`
		} `json:"meta"`
	} `json:"icon,omitempty"`
	BottomSheet struct {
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
	} `json:"bottomSheet"`
	CardContent struct {
		LabelList *struct {
			Labels      []any  `json:"labels"`
			Symbol      string `json:"symbol"`
			SymbolColor string `json:"symbolColor"`
		} `json:"labelList,omitempty"`
		Options []any `json:"options"`
		Title   *struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"title,omitempty"`
	} `json:"cardContent"`
	ID       string `json:"id"`
	Required bool   `json:"required"`
	Title    struct {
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

func (radiobuttonscard RadioButtonsCardTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(radiobuttonscard)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewRadioButtonsCardTemplateFromMap(data map[string]any) RadioButtonsCardTemplate {
	var radiobuttonscard RadioButtonsCardTemplate
	if err := dynpages.UnmarshalMap(data, &radiobuttonscard); err != nil {
		return RadioButtonsCardTemplate{}
	}
	return radiobuttonscard
}
