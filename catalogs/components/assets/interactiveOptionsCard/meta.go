package interactiveoptionscard

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type TextMeta struct {
	Text          string `json:"text"`
	TextSize      *int   `json:"textSize"`
	WeightFont    string `json:"weightFont"`
	TextColor     string `json:"textColor"`
	TextAlignment string `json:"textAlignment"`
}

type ValidationErrorMeta struct {
	RegexInline string `json:"regexInline,omitempty"`
	Text        string `json:"text"`
}

type TemplateValidationError = struct {
	ID          string "json:\"id\""
	RegexInline string "json:\"regexInline,omitempty\""
	Text        string "json:\"text\""
}

type IconMeta struct {
	DefaultTintColor  string `json:"defaultTintColor"`
	InactiveTintColor string `json:"inactiveTintColor"`
	ActiveTintColor   string `json:"activeTintColor"`
	DefaultIcon       string `json:"defaultIcon"`
	InactiveIcon      string `json:"inactiveIcon"`
	ActiveIcon        string `json:"activeIcon"`
}

type HelpIcon struct {
	SubtitleInfo *TextMeta `json:"subtitleInfo"`
}

type Options struct {
	ID    string   `json:"id"`
	Label TextMeta `json:"label"`
}

type ExpandableCard struct {
	Description        *TextMeta `json:"description"`
	HelpIcon           HelpIcon  `json:"helpIcon"`
	LeftIcon           IconMeta  `json:"leftIcon,omitempty"`
	RightIcon          IconMeta  `json:"RightIcon,omitempty"`
	SubtitleCollapsed  *TextMeta `json:"subtitleCollapsed"`
	SubtitleExpandable *TextMeta `json:"subtitleExpandable"`
	SuccessSubtitle    *TextMeta `json:"successSubtitle"`
	SuccessTitle       *TextMeta `json:"successTitle"`
	Title              *TextMeta `json:"title"`
	OptionsTitle       *TextMeta `json:"optionsTitle"`
	Options            []Options `json:"options"`
}

type Meta struct {
	ExpandableCard ExpandableCard `json:"expandableCard"`
	ID             string         `json:"id"`
	IsEnabled      bool           `json:"isEnabled"`
	Required       bool           `json:"required"`
	Type           string         `json:"type"`
	Value          string         `json:"value"`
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
