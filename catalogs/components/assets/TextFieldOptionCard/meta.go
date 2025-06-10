package textfieldoptioncard

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type TextMeta struct {
	Text          string `json:"text"`
	TextSize      *int   `json:"textSize"`
	WeightFont    string `json:"weightFont"`
	TextAlignment string `json:"textAlignment,omitempty"`
	TextColor     string `json:"textColor"`
}

type HelpMeta struct {
	SubtitleInfo TextMeta `json:"subtitleInfo"`
}

type SubTitleTemplate = struct {
	Meta struct {
		Text          string "json:\"text\""
		TextAlignment string "json:\"textAlignment\""
		TextColor     string "json:\"textColor\""
		TextSize      int    "json:\"textSize\""
		WeightFont    string "json:\"weightFont\""
	} "json:\"meta\""
}

type Meta struct {
	ID                   string              `json:"id"`
	IsEnable             bool                `json:"isEnable"`
	Required             bool                `json:"required"`
	Title                TextMeta            `json:"title"`
	SubTitle             TextMeta            `json:"subTitle"`
	HelpIcon             *HelpMeta           `json:"helpIcon,omitempty"`
	InteractiveTextField dynpages.PageComponent `json:"interactiveTextField"`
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
