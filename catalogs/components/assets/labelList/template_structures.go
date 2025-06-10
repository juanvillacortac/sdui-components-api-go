package labellist

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type LabelListTemplate struct {
	ID        string `json:"id"`
	LabelList struct {
		Labels      []any  `json:"labels"`
		Symbol      string `json:"symbol"`
		SymbolColor string `json:"symbolColor"`
	} `json:"labelList"`
	Type string `json:"type"`
}

func (labellist LabelListTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(labellist)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewLabelListTemplateFromMap(data map[string]any) LabelListTemplate {
	var labellist LabelListTemplate
	if err := dynpages.UnmarshalMap(data, &labellist); err != nil {
		return LabelListTemplate{}
	}
	return labellist
}
