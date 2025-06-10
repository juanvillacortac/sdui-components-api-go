package bottomsheet

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

const defaultIcon = "https://media.corporacionbi.com/Imagenes/root/common/help.png"

var defaultContentTitle = ContentItemTextValues{
	TextSize:      16,
	WeightFont:    "regular",
	TextAlignment: "left",
	TextColor:     "#003865",
}

var defaultContentDescription = ContentItemTextValues{
	TextSize:      16,
	WeightFont:    "regular",
	TextAlignment: "left",
	TextColor:     "#4F5151",
}

var defaultTitle = TextTemplateValues{
	TextSize:      16,
	WeightFont:    "bold",
	TextAlignment: "left",
	TextColor:     "#003865",
}

var defaultLabel = TextTemplateValues{
	TextSize:      14,
	WeightFont:    "bold",
	TextAlignment: "left",
	TextColor:     "#003865",
}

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

type TextMeta struct {
	Value      string `json:"value"`
	Color      string `json:"color"`
	Size       int    `json:"size,omitempty"`
	Alignment  string `json:"alignment,omitempty"`
	WeightFont string `json:"weightFont"`
	Underline  bool   `json:"underline"`
	URL        string `json:"url"`
}

// You can define your meta properties here
type Meta struct {
	ID      string   `json:"id"`
	Label   TextMeta `json:"label"`
	Icon    string   `json:"icon"`
	Title   TextMeta `json:"title"`
	Content []struct {
		Title       *TextMeta `json:"title"`
		Description *TextMeta `json:"description"`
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
