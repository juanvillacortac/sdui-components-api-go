package bottomsheetv2

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

const defaultIcon = "https://media.corporacionbi.com/Imagenes/root/common/help.png"

type TextTemplateValues = struct {
	Text          string `json:"text"`
	TextAlignment string `json:"textAlignment"`
	TextColor     string `json:"textColor"`
	TextSize      int    `json:"textSize"`
	WeightFont    string `json:"weightFont"`
}

type ContentItemTextValues = struct {
	Text          string  `json:"text"`
	TextAlignment string  `json:"textAlignment"`
	TextColor     string  `json:"textColor"`
	TextSize      int     `json:"textSize"`
	Underline     bool    `json:"underline"`
	URL           *string `json:"url,omitempty"`
	WeightFont    string  `json:"weightFont"`
}

type ContentItem = struct {
	Description *struct {
		Meta ContentItemTextValues `json:"meta"`
	} `json:"description,omitempty"`
	Title *struct {
		Meta ContentItemTextValues `json:"meta"`
	} `json:"title,omitempty"`
}

// You can define your meta properties here
type Meta struct {
	ID      string              `json:"id"`
	Label   dynpages.PageComponent `json:"label"`
	Icon    string              `json:"icon"`
	Title   dynpages.PageComponent `json:"title"`
	Content []struct {
		Title       *dynpages.PageComponent `json:"title"`
		Description *dynpages.PageComponent `json:"description"`
	} `json:"content"`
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
