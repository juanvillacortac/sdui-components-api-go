package informativecard

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type InformativeCardTemplate struct {
	Data []struct {
		Subtitle struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"subtitle"`
		Title struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"title"`
	} `json:"data"`
	ID   string `json:"id"`
	Type string `json:"type"`
}

func (informativecard InformativeCardTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(informativecard)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewInformativeCardTemplateFromMap(data map[string]any) InformativeCardTemplate {
	var informativecard InformativeCardTemplate
	if err := dynpages.UnmarshalMap(data, &informativecard); err != nil {
		return InformativeCardTemplate{}
	}
	return informativecard
}
