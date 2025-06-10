package cardoptionsselector

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

var defaultTitle = TextTemplateValues{
	TextSize:      12,
	WeightFont:    "bold",
	TextAlignment: "left",
	TextColor:     "#003865",
}

var defaultSubtitle = TextTemplateValues{
	TextSize:      11,
	WeightFont:    "regular",
	TextAlignment: "left",
	TextColor:     "#4F5151",
}

var defaultDescription = TextTemplateValues{
	TextSize:      11,
	WeightFont:    "regular",
	TextAlignment: "left",
	TextColor:     "#4F5151",
}

type TextMeta struct {
	SecondaryTexts      []string `json:"secondaryTexts,omitempty"`
	SecondaryTextColor  string   `json:"secondaryTextColor,omitempty"`
	SecondaryWeightFont string   `json:"secondaryWeightFont,omitempty"`
	Value               string   `json:"value"`
	Color               string   `json:"color"`
	Size                int      `json:"size,omitempty"`
	Alignment           string   `json:"alignment,omitempty"`
	WeightFont          string   `json:"weightFont"`
}

type Item struct {
	ID               string   `json:"id"`
	IsSelected       bool     `json:"isSelected"`
	Title            TextMeta `json:"title"`
	Subtitle         TextMeta `json:"subtitle"`
	SubtitleSelected TextMeta `json:"subtitleSelected"`
	Description      TextMeta `json:"description"`
	Icon             string   `json:"icon"`
}

// You can define your meta properties here
type Meta struct {
	ID    string `json:"id"`
	Items []Item `json:"items"`
	Value string `json:"value"`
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
