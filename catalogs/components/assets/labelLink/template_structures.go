package labellink

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type LabelLinkTemplate struct {
	ID                string `json:"id"`
	IsInternalDisplay bool   `json:"isInternalDisplay"`
	Meta              struct {
		LinkColor     string `json:"linkColor"`
		LinkText      string `json:"linkText"`
		Text          string `json:"text"`
		TextAlignment string `json:"textAlignment"`
		TextColor     string `json:"textColor"`
		TextSize      int    `json:"textSize"`
		URL           string `json:"url"`
		WeightFont    string `json:"weightFont"`
	} `json:"meta"`
	Type string `json:"type"`
}

func (labellink LabelLinkTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(labellink)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewLabelLinkTemplateFromMap(data map[string]any) LabelLinkTemplate {
	var labellink LabelLinkTemplate
	if err := dynpages.UnmarshalMap(data, &labellink); err != nil {
		return LabelLinkTemplate{}
	}
	return labellink
}
