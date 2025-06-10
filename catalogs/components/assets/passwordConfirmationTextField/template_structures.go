package passwordconfirmationtextfield

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type PasswordConfirmationTextFieldTemplate struct {
	ID                string                        `json:"id"`
	Type              string                        `json:"type"`
	Required          bool                          `json:"required"`
	PasswordField     PasswordTextField             `json:"passwordTextField"`
	ConfirmationField ConfirmationPasswordTextField `json:"confirmationPasswordTextField"`
}

type PasswordTextFieldTemplate struct {
	Required           bool              `json:"required"`
	IsEnable           bool              `json:"isEnable"`
	MinLength          int               `json:"minLength"`
	MaxLength          int               `json:"maxLength"`
	KeyboardType       string            `json:"keyboardType"`
	CustomBorderColor  string            `json:"customBorderColor,omitempty"`
	RightIcon          Icon              `json:"iconRight"`
	SingleValidation   []ValidationError `json:"singleValidation"`
	MultipleValidation []ValidationError `json:"multipleValidation"`
	Title              Label             `json:"title"`
	ErrorLabel         Label             `json:"errorLabel"`
	TextField          TextField         `json:"textField"`
}

type PasswordTextField struct {
	Type          string                    `json:"type"`
	ID            string                    `json:"id"`
	Required      bool                      `json:"required"`
	PasswordField PasswordTextFieldTemplate `json:"passwordField"`
}

type ConfirmationPasswordTextField struct {
	Type             string                    `json:"type"`
	ID               string                    `json:"id"`
	InformativeLabel Label                     `json:"informativeLabel"`
	PasswordField    PasswordTextFieldTemplate `json:"passwordField"`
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
	Meta        Text  `json:"meta"`
	PlaceHolder Label `json:"placeHolder"`
}

type Text struct {
	Value         string  `json:"text"`
	Color         string  `json:"textColor"`
	Size          *int    `json:"textSize,omitempty"`
	WeightFont    string  `json:"weightFont"`
	TextAlignment *string `json:"textAlignment,omitempty"`
}

type Icon struct {
	Meta struct {
		Icon string `json:"icon"`
	} `json:"meta"`
}

func (passwordconfirmationtextfield PasswordConfirmationTextFieldTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(passwordconfirmationtextfield)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewPasswordConfirmationTextFieldTemplateFromMap(data map[string]any) PasswordConfirmationTextFieldTemplate {
	var passwordconfirmationtextfield PasswordConfirmationTextFieldTemplate
	if err := dynpages.UnmarshalMap(data, &passwordconfirmationtextfield); err != nil {
		return PasswordConfirmationTextFieldTemplate{}
	}
	return passwordconfirmationtextfield
}
