package bottomsheetlabellist

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type BottomSheetLabelListTemplate struct {
	Icon          string `json:"icon"`
	ID            string `json:"id"`
	LabelIconList []any  `json:"labelIconList,omitempty"`
	Title         struct {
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

func (bottomsheetlabellist BottomSheetLabelListTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(bottomsheetlabellist)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewBottomSheetLabelListTemplateFromMap(data map[string]any) BottomSheetLabelListTemplate {
	var bottomsheetlabellist BottomSheetLabelListTemplate
	if err := dynpages.UnmarshalMap(data, &bottomsheetlabellist); err != nil {
		return BottomSheetLabelListTemplate{}
	}
	return bottomsheetlabellist
}
