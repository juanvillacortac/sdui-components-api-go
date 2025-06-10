package brandcard

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type BrandCardTemplate struct {
	ID    string `json:"id"`
	Image struct {
		Meta struct {
			Height    int    `json:"height"`
			Icon      string `json:"icon"`
			ScaleType string `json:"scaleType"`
			Width     int    `json:"width"`
		} `json:"meta"`
	} `json:"image"`
	IsChecked bool           `json:"isChecked"`
	LabelList map[string]any `json:"labelList"`
	Title     struct {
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

func (brandcard BrandCardTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(brandcard)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewBrandCardTemplateFromMap(data map[string]any) BrandCardTemplate {
	var brandcard BrandCardTemplate
	if err := dynpages.UnmarshalMap(data, &brandcard); err != nil {
		return BrandCardTemplate{}
	}
	return brandcard
}
