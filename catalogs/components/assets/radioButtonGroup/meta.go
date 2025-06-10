package radiobuttongroup

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type TextMeta struct {
	Value      string `json:"value"`
	Color      string `json:"color"`
	Size       *int   `json:"size,omitempty"`
	Alignment  string `json:"alignment"`
	WeightFont string `json:"weightFont"`
}

type Option struct {
	ID         string `json:"id"`
	Value      string `json:"value"`
	Color      string `json:"color"`
	Size       *int   `json:"size,omitempty"`
	Alignment  string `json:"alignment"`
	WeightFont string `json:"weightFont"`
}

// You can define your meta properties here
type Meta struct {
	ID            string         `json:"id"`
	Title         TextMeta       `json:"title"`
	Options       []Option       `json:"options"`
	Value         string         `json:"option"`
	Required      *bool          `json:"required"`
	SelectedValue string         `json:"selectedValue"`
	BottomSheet   map[string]any `json:"bottomSheet"`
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
