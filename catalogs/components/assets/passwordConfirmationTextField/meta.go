package passwordconfirmationtextfield

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

// You can define your meta properties here
// This structure will be used to automatically
// generate a JSON Schema for documentation or external purposes
type Meta struct {
	ID                string                            `json:"id"`
	Required          *bool                             `json:"required"`
	PasswordField     PasswordTextFieldMeta             `json:"passwordTextField"`
	ConfirmationField ConfirmationPasswordTextFieldMeta `json:"confirmationPasswordTextField"`
}

type PasswordTextFieldMeta struct {
	Type          string       `json:"type"`
	ID            string       `json:"id"`
	Required      *bool        `json:"required"`
	PasswordField PasswordMeta `json:"passwordField"`
}

type ConfirmationPasswordTextFieldMeta struct {
	Type              string               `json:"type"`
	ID                string               `json:"id"`
	InformativeLabel  InformativeLabelMeta `json:"informativeLabel"`
	ConfirmationField PasswordMeta         `json:"passwordField"`
}

type PasswordMeta struct {
	ID                 string                `json:"id"`
	Required           *bool                 `json:"required"`
	IsEnable           *bool                 `json:"isEnable"`
	MinLength          int                   `json:"minLength"`
	MaxLength          int                   `json:"maxLength"`
	KeyboardType       string                `json:"keyboardType"`
	CustomBorderColor  string                `json:"customBorderColor"`
	RightIcon          string                `json:"rightIcon"`
	SingleValidation   []ValidationErrorMeta `json:"singleValidation"`
	MultipleValidation []ValidationErrorMeta `json:"multipleValidation"`
	Title              InformativeLabelMeta  `json:"title"`
	ErrorLabel         InformativeLabelMeta  `json:"errorLabel"`
	InformativeLabel   InformativeLabelMeta  `json:"informativeLabel"`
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
	Meta        TextMeta             `json:"meta"`
	PlaceHolder InformativeLabelMeta `json:"placeHolder"`
}

type TextMeta struct {
	Value         string `json:"text"`
	Color         string `json:"textColor"`
	Size          int    `json:"textSize,omitempty"`
	WeightFont    string `json:"weightFont"`
	TextAlignment string `json:"textAlignment,omitempty"`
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
