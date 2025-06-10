package checkboxlist

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type SelectedValue struct {
	ID    string `json:"id"`
	Value bool   `json:"value"`
}

// You can define your meta properties here
type Meta struct {
	CheckboxList []map[string]any `json:"checkboxList"`
	ID           string           `json:"id"`
	Required     bool             `json:"required"`
	Title        struct {
		Meta struct {
			Text          string `json:"text"`
			TextAlignment string `json:"textAlignment"`
			TextColor     string `json:"textColor"`
			TextSize      int    `json:"textSize"`
			WeightFont    string `json:"weightFont"`
		} `json:"meta"`
	} `json:"title"`
	Type     string `json:"type"`
	Selected any    `json:"selected"`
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
