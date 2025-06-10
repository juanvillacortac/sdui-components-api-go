package countryphonenumbertextfield

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

// You can define your meta properties here
// This structure will be used to automatically
// generate a JSON Schema for documentation or external purposes
type Meta struct {
	ID                   string                    `json:"id" `
	Required             *bool                     `json:"required,omitempty"`
	IsEnable             *bool                     `json:"isEnable,omitempty"`
	Title                *TextMeta                 `json:"title,omitempty" `
	InteractiveTextField *InteractiveTextFieldMeta `json:"textField,omitempty"`
	CountryPhonePicker   *CountryPhonePickerMeta   `json:"countryPhonePicker,omitempty" `
	SelectedValue        *int                      `json:"selectedValue,omitempty" `
}
type CountryPhonePickerMeta struct {
	Title   *LabelMeta                   `json:"title,omitempty" `
	Options []CountryPhonePickerMetaItem `json:"options,omitempty" `
}
type CountryPhonePickerMetaItem struct {
	ID                    int                   `json:"id,omitempty"`
	MinLength             int                   `json:"minLength,omitempty"`
	AdditionalInformation *LabelMeta            `json:"additionalInformation,omitempty"`
	Title                 string                `json:"title,omitempty"`
	Value                 string                `json:"value,omitempty"`
	Icon                  string                `json:"icon,omitempty"`
	Detail                *LabelMeta            `json:"detail,omitempty"`
	LinkedRadioGroup      *LinkedRadioGroupMeta `json:"linkedRadioGroup,omitempty"`
	SingleValidation      []ValidationErrorMeta `json:"singleValidation,omitempty"`
}

type LinkedRadioGroupMeta struct {
	ID      string                     `json:"id,omitempty"`
	Type    string                     `json:"type,omitempty"`
	Title   *LabelMeta                 `json:"title,omitempty"`
	Options []LinkedRadioGroupItemMeta `json:"options,omitempty"`
}
type LinkedRadioGroupItemMeta struct {
	ID    string     `json:"id,omitempty"`
	Label *LabelMeta `json:"label,,omitempty"`
}
type LabelMeta struct {
	Meta TextMeta `json:"meta,omitempty"`
}
type TextMeta struct {
	Text          string `json:"text,omitempty"`
	TextAlignment string `json:"textAlignment,omitempty"`
	TextColor     string `json:"textColor,omitempty"`
	TextSize      int    `json:"textSize,omitempty"`
	WeightFont    string `json:"weightFont,omitempty"`
}
type TextFieldMeta struct {
	Meta        *TextMeta `json:"meta,omitempty"`
	PlaceHolder *TextMeta `json:"placeHolder,omitempty"`
}

type ValidationErrorMeta struct {
	ID          string  `json:"id"`
	RegexInline *string `json:"regexInline,omitempty"`
	Text        string  `json:"text"`
}

type InteractiveTextFieldMeta struct {
	ID                string                `json:"id,omitempty"`
	Required          *bool                 `json:"required,omitempty"`
	IsEnable          *bool                 `json:"isEnable,omitempty"`
	MaxLength         int                   `json:"maxLength,omitempty"`
	MinLength         int                   `json:"minLength,omitempty"`
	CustomBorderColor string                `json:"customBorderColor,omitempty"`
	KeyboardType      string                `json:"keyboardType,omitempty"`
	Title             *LabelMeta            `json:"title,omitempty"`
	ErrorLabel        *LabelMeta            `json:"errorLabel,omitempty"`
	TextField         *TextFieldMeta        `json:"textField,omitempty"`
	SingleValidation  []ValidationErrorMeta `json:"singleValidation,omitempty"`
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
