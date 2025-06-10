package cardproductsselector

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

const defaultHeadbandIcon = "https://media.corporacionbi.com/Imagenes/root/common/eye.png"

var defaultHeaderTitle = TextTemplateValues{
	TextSize:      12,
	WeightFont:    "bold",
	TextAlignment: "left",
	TextColor:     "#003865",
}

var defaultHeaderSubtitle = TextTemplateValues{
	TextSize:      11,
	WeightFont:    "regular",
	TextAlignment: "left",
	TextColor:     "#4F5151",
}

var defaultBodyTitle = TextTemplateValues{
	TextSize:      16,
	WeightFont:    "bold",
	TextAlignment: "left",
	TextColor:     "#003865",
}

var defaultBodySubtitle = TextTemplateValues{
	TextSize:      12,
	WeightFont:    "regular",
	TextAlignment: "left",
	TextColor:     "#003865",
}

var defaultBodyDescription = TextTemplateValues{
	TextSize:      11,
	WeightFont:    "regular",
	TextAlignment: "left",
	TextColor:     "#4F5151",
}

var defaultHeadbandLabel = TextTemplateValues{
	TextSize:      11,
	WeightFont:    "bold",
	TextAlignment: "center",
	TextColor:     "#FDFDFD",
}

var defaultHeadbandLabelListDescription = TextTemplateValues{
	TextSize:      14,
	WeightFont:    "regular",
	TextAlignment: "left",
	TextColor:     "#4F5151",
}

type TextMeta struct {
	Value      string `json:"value"`
	Color      string `json:"color"`
	Size       int    `json:"size,omitempty"`
	Alignment  string `json:"alignment,omitempty"`
	WeightFont string `json:"weightFont"`
}

type LabelList struct {
	Symbol      string     `json:"symbol"`
	SymbolColor string     `json:"symbolColor"`
	Labels      []TextMeta `json:"labels"`
}

type InformativeHeadband struct {
	Label     TextMeta  `json:"label"`
	Icon      string    `json:"icon"`
	Subtitle  TextMeta  `json:"subtitle"`
	Title     TextMeta  `json:"title"`
	LabelList LabelList `json:"labelList"`
}

type Item struct {
	ID                     string              `json:"id"`
	BodyDescription        TextMeta            `json:"bodyDescription"`
	BodySubtitle           TextMeta            `json:"bodySubtitle"`
	BodyTitle              TextMeta            `json:"bodyTitle"`
	HeaderSubtitle         TextMeta            `json:"headerSubtitle"`
	HeaderSubtitleSelected TextMeta            `json:"headerSubtitleSelected"`
	HeaderTitle            TextMeta            `json:"headerTitle"`
	HeaderTitleSelected    TextMeta            `json:"headerTitleSelected"`
	Icon                   string              `json:"icon"`
	InformativeHeadband    InformativeHeadband `json:"informativeHeadband"`
}

type SelectedValue struct {
	ID    string `json:"id"`
	Value struct {
		Selected bool `json:"selected"`
	} `json:"value"`
}

// You can define your meta properties here
type Meta struct {
	ID            string   `json:"id"`
	Text          string   `json:"text"`
	Items         []Item   `json:"items"`
	DisabledItems []string `json:"disabledItems"`
	Selected      any      `json:"selected"`
}

func (meta Meta) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(meta)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewMetaFromMap(data map[string]any) (Meta, error) {
	var meta Meta
	if err := dynpages.UnmarshalMap(data, &meta); err != nil {
		return Meta{}, err
	}
	return meta, nil
}
