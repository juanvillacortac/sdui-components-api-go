package passwordtextfield

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

// You can define your meta properties here
// This structure will be used to automatically
// generate a JSON Schema for documentation or external purposes
type Meta struct {
	ID                 string                `json:"id"`
	IsEnable           *bool                 `json:"isEnable"`
	Required           *bool                 `json:"required"`
	MinLength          int                   `json:"minLength"`
	MaxLength          int                   `json:"maxLength"`
	CustomBorderColor  string                `json:"customBorderColor"`
	KeyboardType       string                `json:"keyboardType"`
	RightIcon          string                `json:"rightIcon"`
	Title              InformativeLabelMeta  `json:"title"`
	ErrorLabel         InformativeLabelMeta  `json:"errorLabel"`
	InformativeLabel   InformativeLabelMeta  `json:"informativeLabel"`
	SingleValidation   []ValidationErrorMeta `json:"singleValidation"`
	MultipleValidation []ValidationErrorMeta `json:"multipleValidation"`
	TextField          TextFieldMeta         `json:"textField"`
}

type ValidationErrorMeta struct {
	ID          string  `json:"id"`
	Text        string  `json:"text"`
	RegexInline *string `json:"regexInline,omitempty"`
}

type InformativeLabelMeta struct {
	Meta TextMeta `json:"meta"`
}
type TextFieldMeta struct {
	Meta        TextMeta `json:"meta"`
	PlaceHolder TextMeta `json:"placeHolder"`
}

type TextMeta struct {
	Value         string  `json:"value"`
	Color         string  `json:"color"`
	Size          *int    `json:"size,omitempty"`
	WeightFont    string  `json:"weightFont"`
	TextAlignment *string `json:"textAlignment,omitempty"`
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
