package labeliconcard

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type metaTextTemplate struct {
	Meta TextMeta `json:"meta"`
}

type labelIconCardTemplate struct {
	ID            string `json:"id"`
	Type          string `json:"type"`
	ComponentCard struct {
		SubtitleExpandable *metaTextTemplate `json:"subtitleExpandable,omitempty"`
		Title              *metaTextTemplate `json:"title,omitempty"`
		LabelIconList      []struct {
			Type      string `json:"type"`
			Id        string `json:"id"`
			LabelIcon struct {
				Label struct {
					Meta struct {
						Text          string `json:"text"`
						TextAlignment string `json:"textAlignment"`
						TextColor     string `json:"textColor"`
						TextSize      int    `json:"textSize"`
						WeightFont    string `json:"weightFont"`
					} `json:"meta"`
				} `json:"label"`
				Icon struct {
					Meta struct {
						ForegroundColor string `json:"foregroundColor"`
						Gravity         string `json:"gravity"`
						Icon            string `json:"icon"`
					} `json:"meta"`
				} `json:"icon"`
			} `json:"labelIcon"`
		} `json:"labelIconList"`
	} `json:"componentCard"`
}

func (interactivecard labelIconCardTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(interactivecard)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewLabelIconCardTemplateFromMap(data map[string]any) labelIconCardTemplate {
	var interactivecard labelIconCardTemplate
	if err := dynpages.UnmarshalMap(data, &interactivecard); err != nil {
		return labelIconCardTemplate{}
	}
	return interactivecard
}
