package interactivetextfieldscard

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type TextMeta struct {
	Value      string `json:"value"`
	Color      string `json:"color"`
	Size       *int   `json:"size,omitempty"`
	WeightFont string `json:"weightFont"`
}

// You can define your meta properties here
type Meta struct {
	Title              TextMeta         `json:"title"`
	Icon               string           `json:"icon"`
	SuccessTitle       TextMeta         `json:"successTitle"`
	ErrorTitle         TextMeta         `json:"errorTitle"`
	SubtitleExpandable TextMeta         `json:"subtitleExpandable"`
	SubtitleCollapsed  TextMeta         `json:"subtitleCollapsed"`
	SuccessSubtitle    TextMeta         `json:"successSubtitle"`
	ErrorSubtitle      TextMeta         `json:"errorSubtitle"`
	Help               *TextMeta        `json:"help"`
	Required           *bool            `json:"required"`
	ID                 string           `json:"id"`
	TextFields         []map[string]any `json:"textFields"`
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
