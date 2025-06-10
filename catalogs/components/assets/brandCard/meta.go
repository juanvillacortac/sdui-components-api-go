package brandcard

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type ImageMeta struct {
	Icon      string `json:"icon"`
	Width     *int   `json:"width"`
	Height    *int   `json:"height"`
	ScaleType string `json:"scaleType"`
}

type TextMeta struct {
	Text          string `json:"text"`
	TextSize      *int   `json:"textSize"`
	WeightFont    string `json:"weightFont"`
	TextAlignment string `json:"textAlignment,omitempty"`
	TextColor     string `json:"textColor"`
}

type Meta struct {
	ID        string              `json:"id"`
	IsChecked *bool               `json:"isChecked"`
	Image     ImageMeta           `json:"image"`
	Title     TextMeta            `json:"title"`
	LabelList dynpages.PageComponent `json:"labelList"`
}

func (meta Meta) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(meta)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewMetaFromMap(data map[string]any) Meta {
	var meta Meta
	if err := dynpages.UnmarshalMap(data, &meta); err != nil {
		return Meta{}
	}
	return meta
}
