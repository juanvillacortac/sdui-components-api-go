package checkbox

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

var defaultTitleHelp = struct {
	Meta TextData `json:"meta"`
}{
	Meta: TextData{
		TextSize:   14,
		WeightFont: "bold",
		TextColor:  "#003865",
	},
}

type TextData = struct {
	Text          string `json:"text"`
	TextAlignment string `json:"textAlignment"`
	TextColor     string `json:"textColor"`
	TextSize      int    `json:"textSize"`
	WeightFont    string `json:"weightFont"`
}

// You can define your meta properties here
type Meta struct {
	DefaultValue      bool           `json:"defaultValue"`
	ID                string         `json:"id"`
	IsEnabled         bool           `json:"isEnabled"`
	Required          bool           `json:"required"`
	SelectedValue     bool           `json:"selectedValue"`
	BottomSheet       map[string]any `json:"bottomSheet"`
	CheckboxAlignment string         `json:"checkboxAlignment"`
	TitleHelp         *TextData      `json:"titleHelp"`
	Title             *struct {
		Meta struct {
			SecondaryText       []string `json:"secondaryText"`
			SecondaryTextColor  string   `json:"secondaryTextColor"`
			SecondaryWeightFont string   `json:"secondaryWeightFont"`
			Text                string   `json:"text"`
			TextAlignment       string   `json:"textAlignment"`
			TextColor           string   `json:"textColor"`
			TextSize            int      `json:"textSize"`
			WeightFont          string   `json:"weightFont"`
		} `json:"meta"`
	} `json:"title"`
	Type string `json:"type"`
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
