package passwordtextfield

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type PasswordTextFieldTemplate struct {
	ID                 string            `json:"id"`
	Type               string            `json:"type"`
	Required           bool              `json:"required"`
	IsEnable           bool              `json:"isEnable"`
	MinLength          int               `json:"minLength"`
	MaxLength          int               `json:"maxLength"`
	KeyboardType       string            `json:"keyboardType"`
	CustomBorderColor  string            `json:"customBorderColor,omitempty"`
	RightIcon          Icon              `json:"rightIcon"`
	SingleValidation   []ValidationError `json:"singleValidation"`
	MultipleValidation []ValidationError `json:"multipleValidation"`
	Title              Label             `json:"title"`
	ErrorLabel         Label             `json:"errorLabel"`
	InformativeLabel   Label             `json:"informativeLabel"`
	TextField          TextField         `json:"textField"`
}

type ValidationError struct {
	ID          string `json:"id"`
	Text        string `json:"text"`
	RegexInline string `json:"regexInline,omitempty"`
}

type Label struct {
	Meta Text `json:"meta"`
}

type TextField struct {
	Meta        Text `json:"meta"`
	PlaceHolder Text `json:"placeHolder"`
}

type Text struct {
	Value         string  `json:"value"`
	Color         string  `json:"color"`
	Size          *int    `json:"size,omitempty"`
	WeightFont    string  `json:"weightFont"`
	TextAlignment *string `json:"textAlignment,omitempty"`
}

type Icon struct {
	Meta struct {
		Icon string `json:"icon"`
	} `json:"meta"`
}

func (passwordtextfield PasswordTextFieldTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(passwordtextfield)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewPasswordTextFieldTemplateFromMap(data map[string]any) PasswordTextFieldTemplate {
	var passwordtextfield PasswordTextFieldTemplate
	if err := dynpages.UnmarshalMap(data, &passwordtextfield); err != nil {
		return PasswordTextFieldTemplate{}
	}
	return passwordtextfield
}
