package progressbar

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

// You can define your meta properties here
type Meta struct {
	ID                 string `json:"id"`
	Step               int    `json:"step"`
	TotalSteps         int    `json:"totalSteps"`
	BarBackgroundColor string `json:"barBackgroundColor"`
	BarColor           string `json:"barColor"`
	Text               string `json:"text"`
	TextAlignment      string `json:"textAlignment"`
	TextColor          string `json:"textColor"`
	TextSize           int    `json:"textSize"`
	WeightFont         string `json:"weightFont"`
	Required           bool   `json:"required"`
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
