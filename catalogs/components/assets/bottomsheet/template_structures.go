package bottomsheet

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type BottomsheetTemplate struct {
	BottomSheet struct {
		Content []struct {
			Description *struct {
				Meta struct {
					Text          string  `json:"text"`
					TextAlignment string  `json:"textAlignment"`
					TextColor     string  `json:"textColor"`
					TextSize      int     `json:"textSize"`
					Underline     bool    `json:"underline"`
					URL           *string `json:"url,omitempty"`
					WeightFont    string  `json:"weightFont"`
				} `json:"meta"`
			} `json:"description,omitempty"`
			Title *struct {
				Meta struct {
					Text          string  `json:"text"`
					TextAlignment string  `json:"textAlignment"`
					TextColor     string  `json:"textColor"`
					TextSize      int     `json:"textSize"`
					Underline     bool    `json:"underline"`
					URL           *string `json:"url,omitempty"`
					WeightFont    string  `json:"weightFont"`
				} `json:"meta"`
			} `json:"title,omitempty"`
		} `json:"content,omitempty"`
		IconAction struct {
			Meta struct {
				Icon string `json:"icon"`
			} `json:"meta"`
		} `json:"iconAction"`
		Title struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"title"`
		TitleAction struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"titleAction"`
	} `json:"bottomSheet"`
	ID   string `json:"id"`
	Type string `json:"type"`
}

func (bottomsheet BottomsheetTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(bottomsheet)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewBottomsheetTemplateFromMap(data map[string]any) BottomsheetTemplate {
	var bottomsheet BottomsheetTemplate
	if err := dynpages.UnmarshalMap(data, &bottomsheet); err != nil {
		return BottomsheetTemplate{}
	}
	return bottomsheet
}
