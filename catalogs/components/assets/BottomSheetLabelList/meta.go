package bottomsheetlabellist

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

// You can define your meta properties here
// This structure will be used to automatically
// generate a JSON Schema for documentation or external purposes
type Meta struct {
	LabelIconList []dynpages.PageComponent `json:"labelIconList"`
	Title         TextMeta              `json:"title"`
	Icon          string                `json:"icon"`
}

type TextMeta struct {
	Value      string `json:"value"`
	Color      string `json:"color"`
	Size       int    `json:"size,omitempty"`
	Alignment  string `json:"alignment,omitempty"`
	WeightFont string `json:"weightFont"`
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
