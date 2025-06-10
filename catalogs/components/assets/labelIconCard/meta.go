package labeliconcard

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
	Title              *TextMeta `json:"title"`
	SubtitleExpandable *TextMeta `json:"subtitleExpandable"`
	LabelIconList      []struct {
		Type      string `json:"type"`
		Id        string `json:"id"`
		LabelIcon struct {
			Icon struct {
				Meta struct {
					ForegroundColor string `json:"foregroundColor"`
					Gravity         string `json:"gravity"`
					Icon            string `json:"icon"`
				} `json:"meta"`
			} `json:"icon"`
			Label struct {
				Meta struct {
					Text          string `json:"text"`
					TextAlignment string `json:"textAlignment"`
					TextColor     string `json:"textColor"`
					TextSize      int    `json:"textSize"`
					WeightFont    string `json:"weightFont"`
				} `json:"meta"`
			} `json:"label"`
		} `json:"labelIcon"`
	} `json:"labelIconList,omitempty"`
}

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
