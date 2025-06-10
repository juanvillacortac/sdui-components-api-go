package interactivetextfield

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type TextMeta struct {
	Value         string  `json:"value"`
	Color         string  `json:"color"`
	Size          *int    `json:"size,omitempty"`
	WeightFont    string  `json:"weightFont"`
	TextAlignment *string `json:"textAlignment,omitempty"`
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

// You can define your meta properties here
type Meta struct {
	ID                     string                         `json:"id"`
	IsEnable               *bool                          `json:"isEnable"`
	Required               *bool                          `json:"required"`
	KeyboardType           string                         `json:"keyboardType"`
	AutocapitalizationType string                         `json:"autocapitalizationType"`
	MaxLength              *int                           `json:"maxLength"`
	MinLength              *int                           `json:"minLength"`
	Regex                  string                         `json:"regex"`
	Title                  TextMeta                       `json:"title"`
	Subtitle               *TextMeta                      `json:"subtitle"`
	HelpIcon               *TextMeta                      `json:"helpIcon"`
	Text                   TextMeta                       `json:"text"`
	PlaceHolder            TextMeta                       `json:"placeHolder"`
	ErrorLabel             TextMeta                       `json:"errorLabel"`
	CustomBorderColor      *string                        `json:"customBorderColor,omitempty"`
	Validate               bool                           `json:"validate"`
	ValidationErrors       map[string]ValidationErrorMeta `json:"validationErrors"`
	IsMultipleValidation   bool                           `json:"isMultipleValidation"`
	ReplaceValidations     bool                           `json:"replaceValidations"`
	OmitLengthValidation   bool                           `json:"omitLengthValidation"`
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
