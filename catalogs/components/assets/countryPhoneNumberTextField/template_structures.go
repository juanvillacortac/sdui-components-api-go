package countryphonenumbertextfield

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type CountryPhonePicker struct {
	Title   Label                    `json:"title" yaml:"title"`
	Options []CountryPhonePickerItem `json:"options" yaml:"options"`
}
type CountryPhonePickerItem struct {
	ID                    int               `json:"id" yaml:"id"`
	MinLength             int               `json:"minLength" yaml:"minLength"`
	AdditionalInformation *Label            `json:"additionalInformation,omitempty" yaml:"additionalInformation"`
	Title                 string            `json:"title" yaml:"title"`
	Value                 string            `json:"value" yaml:"value"`
	Icon                  string            `json:"icon" yaml:"icon"`
	Detail                Label             `json:"detail" yaml:"detail"`
	LinkedRadioGroup      *LinkedRadioGroup `json:"linkedRadioGroup,omitempty" yaml:"linkedRadioGroup"`
	SingleValidation      []ValidationError `json:"singleValidation" yaml:"singleValidation"`
}
type LinkedRadioGroup struct {
	ID      string                 `json:"id" yaml:"id"`
	Type    string                 `json:"type" yaml:"type"`
	Title   Label                  `json:"title" yaml:"title"`
	Options []LinkedRadioGroupItem `json:"options" yaml:"options"`
}
type LinkedRadioGroupItem struct {
	ID    string `json:"id" yaml:"id"`
	Label Label  `json:"label" yaml:"label"`
}
type ValidationError struct {
	ID          string  `json:"id" yaml:"id"`
	RegexInline *string `json:"regexInline,omitempty" yaml:"regexInline,omitempty"`
	Text        string  `json:"text" yaml:"text"`
}
type TextField struct {
	Meta        Text  `json:"meta"`
	PlaceHolder Label `json:"placeHolder"`
}
type InteractiveTextField struct {
	ID                string            `json:"id" yaml:"id"`
	Type              string            `json:"type" yaml:"type"`
	Required          bool              `json:"required" yaml:"required"`
	IsEnable          bool              `json:"isEnable" yaml:"isEnable"`
	MaxLength         int               `json:"maxLength" yaml:"maxLength"`
	MinLength         int               `json:"minLength" yaml:"minLength"`
	CustomBorderColor string            `json:"customBorderColor" yaml:"customBorderColor"`
	KeyboardType      string            `json:"keyboardType" yaml:"keyboardType"`
	Title             Label             `json:"title" yaml:"title"`
	ErrorLabel        Label             `json:"errorLabel" yaml:"errorLabel"`
	TextField         TextField         `json:"textField" yaml:"textField"`
	SingleValidation  []ValidationError `json:"singleValidation" yaml:"singleValidation"`
}
type Label struct {
	Meta Text `json:"meta" yaml:"meta"`
}
type Text struct {
	Text          string `json:"text" yaml:"text"`
	TextAlignment string `json:"textAlignment" yaml:"textAlignment"`
	TextColor     string `json:"textColor" yaml:"textColor"`
	TextSize      int    `json:"textSize" yaml:"textSize"`
	WeightFont    string `json:"weightFont" yaml:"weightFont"`
}

type CountryPhoneNumberTextFieldTemplate struct {
	ID                 string                 `json:"id" yaml:"id"`
	Type               string                 `json:"type" yaml:"type"`
	Required           bool                   `json:"required" yaml:"required"`
	IsEnable           bool                   `json:"isEnable" yaml:"isEnable"`
	Title              Label                  `json:"title" yaml:"title"`
	TextField          InteractiveTextField   `json:"textField" yaml:"textField"`
	CountryPhonePicker CountryPhonePicker     `json:"countryPhonePicker" yaml:"countryPhonePicker"`
	SelectedValue      CountryPhonePickerItem `json:"selectedValue" yaml:"selectedValue"`
}

func (countryphonenumbertextfield CountryPhoneNumberTextFieldTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(countryphonenumbertextfield)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewCountryPhoneNumberTextFieldTemplateFromMap(data map[string]any) CountryPhoneNumberTextFieldTemplate {
	var countryphonenumbertextfield CountryPhoneNumberTextFieldTemplate
	if err := dynpages.UnmarshalMap(data, &countryphonenumbertextfield); err != nil {
		return CountryPhoneNumberTextFieldTemplate{}
	}
	return countryphonenumbertextfield
}
