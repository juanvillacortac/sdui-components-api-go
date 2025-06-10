package interactivecomponentscard

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type TextMeta struct {
	Text          string `json:"text"`
	TextSize      *int   `json:"textSize"`
	WeightFont    string `json:"weightFont"`
	TextColor     string `json:"textColor"`
	TextAlignment string `json:"textAlignment"`
}

type HelpMeta struct {
	SubtitleInfo TextMeta `json:"subtitleInfo"`
}

type ComponentCard struct {
	IsCollapsed        bool                  `json:"isCollapsed"`
	Title              TextMeta              `json:"title"`
	SubtitleCollapsed  *TextMeta             `json:"subtitleCollapsed"`
	SubtitleExpandable *TextMeta             `json:"subtitleExpandable"`
	HelpIcon           *HelpMeta             `json:"helpIcon"`
	ErrorTitle         TextMeta              `json:"errorTitle"`
	ErrorSubtitle      TextMeta              `json:"errorSubtitle"`
	Components         []dynpages.PageComponent `json:"components"`
}

// You can define your meta properties here
type Meta struct {
	ID            string        `json:"id"`
	Type          string        `json:"type"`
	ComponentCard ComponentCard `json:"componentCard"`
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
