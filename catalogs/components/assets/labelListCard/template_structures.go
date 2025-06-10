package labellistcard

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type LabelListCardTemplate struct {
	ComponentCard struct {
		IsCollapsed       bool           `json:"isCollapsed"`
		LabelList         map[string]any `json:"labelList"`
		SubtitleCollapsed struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"subtitleCollapsed"`
		SubtitleExpandable struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"subtitleExpandable"`
		Title struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"title"`
	} `json:"componentCard"`
	Icon *struct {
		Meta struct {
			Icon string `json:"icon"`
		} `json:"meta"`
	} `json:"icon,omitempty"`
	ID   string `json:"id"`
	Type string `json:"type"`
}

func (labellistcard LabelListCardTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(labellistcard)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewLabelListCardTemplateFromMap(data map[string]any) LabelListCardTemplate {
	var labellistcard LabelListCardTemplate
	if err := dynpages.UnmarshalMap(data, &labellistcard); err != nil {
		return LabelListCardTemplate{}
	}
	return labellistcard
}
