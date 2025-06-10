package accountselector

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

// You can define your meta properties here
// This structure will be used to automatically
// generate a JSON Schema for documentation or external purposes
type Meta struct {
	ID            string            `json:"id"`
	Title         TextMeta          `json:"title"`
	Type          string            `json:"type"`
	Required      bool              `json:"required"`
	AccountPicker AccountPickerMeta `json:"accountPicker"`
	BottomSheet   map[string]any    `json:"bottomSheet"`
}

type AccountPickerMeta struct {
	ID            string                `json:"id"`
	SubTitle      TextMeta              `json:"subTitle"`
	Title         TextMeta              `json:"title"`
	LeftIcon      IconMeta              `json:"leftIcon"`
	RightIcon     IconMeta              `json:"rightIcon"`
	Accounts      []dynpages.PageComponent `json:"accounts"`
	SelectedValue dynpages.PageComponent   `json:"selectedValue"`
}

type TextMeta = struct {
	Text          string `json:"text"`
	TextAlignment string `json:"textAlignment"`
	TextColor     string `json:"textColor"`
	TextSize      int    `json:"textSize"`
	WeightFont    string `json:"weightFont"`
}

type IconMeta = struct {
	ActiveIcon        string `json:"activeIcon"`
	ActiveTintColor   string `json:"activeTintColor"`
	DefaultIcon       string `json:"defaultIcon"`
	DefaultTintColor  string `json:"defaultTintColor"`
	InactiveIcon      string `json:"inactiveIcon"`
	InactiveTintColor string `json:"inactiveTintColor"`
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
