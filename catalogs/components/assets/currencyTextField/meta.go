package currencytextfield

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type TextMeta struct {
	Text          string `json:"text"`
	TextSize      *int   `json:"size"`
	WeightFont    string `json:"weightFont"`
	TextAlignment string `json:"textAlignment,omitempty"`
	TextColor     string `json:"color"`
}

type ValidationErrorMeta struct {
	ID          string `json:"id"`
	Text        string `json:"text"`
	RegexInline string `json:"regexInline,omitempty"`
}

type TextFieldMeta struct {
	Content     TextMeta `json:"content"`
	Placeholder TextMeta `json:"placeholder"`
	PrefixText  TextMeta `json:"prefixText"`
}

type TemplateValidationError = struct {
	ID          string "json:\"id\""
	RegexInline string "json:\"regexInline,omitempty\""
	Text        string "json:\"text\""
}

type Meta struct {
	ID                string                `json:"id"`
	Required          *bool                 `json:"required"`
	IsEnable          *bool                 `json:"isEnable"`
	MinLength         *int                  `json:"minLength"`
	MaxLength         *int                  `json:"maxLength"`
	KeyboardType      string                `json:"keyboardType"`
	Title             TextMeta              `json:"title"`
	TextField         TextFieldMeta         `json:"textField"`
	ErrorLabel        TextMeta              `json:"errorLabel"`
	CustomBorderColor *string               `json:"customBorderColor,omitempty"`
	ValidationErrors  []ValidationErrorMeta `json:"validationErrors"`
	BottomSheet       map[string]any        `json:"bottomSheet"`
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
