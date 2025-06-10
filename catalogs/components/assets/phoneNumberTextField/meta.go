package phonenumbertextfield

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type IconRigthTemplate = struct {
	Meta IconRight `json:"meta"`
}

type TextMeta struct {
	Text       string `json:"value,omitempty"`
	TextSize   *int   `json:"size"`
	WeightFont string `json:"weightFont"`
	TextColor  string `json:"color"`
}

type ValidationErrorMeta struct {
	ID          string `json:"id"`
	Text        string `json:"text"`
	RegexInline string `json:"regexInline,omitempty"`
}

type TemplateValidationError = struct {
	ID          string "json:\"id\""
	RegexInline string "json:\"regexInline,omitempty\""
	Text        string "json:\"text\""
}

type IconRight = struct {
	Icon string `json:"icon"`
}

// You can define your meta properties here
type Meta struct {
	ID                string                `json:"id"`
	BottomSheet       map[string]any        `json:"bottomSheet,omitempty" jsonschema:"-"`
	Required          *bool                 `json:"true"`
	IsEnable          *bool                 `json:"isEnable"`
	MinLength         *int                  `json:"minLength"`
	MaxLength         *int                  `json:"maxLength"`
	KeyboardType      string                `json:"keyboardType"`
	Regex             string                `json:"regex"`
	Title             TextMeta              `json:"title"`
	TextField         TextMeta              `json:"text"`
	Placeholder       TextMeta              `json:"placeholder"`
	PrefixIcon        string                `json:"prefixIcon"`
	CustomBorderColor *string               `json:"customBorderColor,omitempty"`
	PrefixText        TextMeta              `json:"prefixText"`
	ErrorLabel        TextMeta              `json:"errorLabel"`
	IconRight         *IconRight            `json:"iconRight,omitempty"`
	ValidationErrors  []ValidationErrorMeta `json:"validationErrors"`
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
