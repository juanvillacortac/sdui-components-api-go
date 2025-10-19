package interactiveselfiecard

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type TextMeta struct {
	Value      string `json:"value"`
	Color      string `json:"color"`
	Size       *int   `json:"size,omitempty"`
	WeightFont string `json:"weightFont"`
	Alignment  string `json:"alignment"`
}

// You can define your meta properties here
type Meta struct {
	ID                 string   `json:"id"`
	IsEnable           *bool    `json:"isEnable"`
	Required           *bool    `json:"required"`
	Title              TextMeta `json:"title"`
	Subtitle           TextMeta `json:"subtitle"`
	Description        TextMeta `json:"description"`
	Value              *string  `json:"value"`
	ShouldRecordVideo  *bool    `json:"shouldRecordVideo,omitempty"`
	SubtitleCollapsed  TextMeta `json:"subtitleCollapsed"`
	SubtitleExpandable TextMeta `json:"subtitleExpandable"`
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
