package labellistcard

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type TextMeta struct {
	Text          string `json:"text"`
	TextSize      *int   `json:"textSize"`
	WeightFont    string `json:"weightFont"`
	TextAlignment string `json:"textAlignment,omitempty"`
	TextColor     string `json:"textColor"`
}

type ComponentMeta struct {
	IsCollapsed        *bool               `json:"isCollapsed"`
	Title              TextMeta            `json:"title"`
	SubtitleCollapsed  TextMeta            `json:"subtitleCollapsed"`
	SubtitleExpandable TextMeta            `json:"subtitleExpandable"`
	LabelList          dynpages.PageComponent `json:"labelList"`
	Icon               string              `json:"icon,omitempty"`
}

type Meta struct {
	ID            string        `json:"id"`
	ComponentCard ComponentMeta `json:"componentCard"`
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
