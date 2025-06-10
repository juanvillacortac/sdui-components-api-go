package textfield

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type TextMeta struct {
	Value      string `json:"value"`
	Color      string `json:"color"`
	Size       *int   `json:"size,omitempty"`
	WeightFont string `json:"weightFont"`
}

// You can define your meta properties here
type Meta struct {
	ID           string   `json:"id"`
	IsEnable     *bool    `json:"isEnable"`
	Required     *bool    `json:"required"`
	KeyboardType string   `json:"keyboardType"`
	MaxLength    *int     `json:"maxLength"`
	MinLength    *int     `json:"minLength"`
	Regex        string   `json:"regex"`
	RegexInline  string   `json:"regexInline"`
	Text         TextMeta `json:"text"`
	PlaceHolder  TextMeta `json:"placeHolder"`
	Validate     bool     `json:"validate"`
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
