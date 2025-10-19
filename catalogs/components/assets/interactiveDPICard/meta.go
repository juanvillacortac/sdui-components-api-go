package interactivedpicard

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type TextMeta struct {
	Value      string `json:"value"`
	Color      string `json:"color"`
	Size       *int   `json:"size,omitempty"`
	WeightFont string `json:"weightFont"`
	Text       string `json:"text"`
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
	ID                         string                         `json:"id"`
	IsEnable                   *bool                          `json:"isEnable"`
	Required                   *bool                          `json:"required"`
	KeyboardType               string                         `json:"keyboardType"`
	MaxLength                  *int                           `json:"maxLength"`
	MinLength                  *int                           `json:"minLength"`
	Regex                      string                         `json:"regex"`
	Title                      TextMeta                       `json:"title"`
	Text                       TextMeta                       `json:"text"`
	PlaceHolder                TextMeta                       `json:"placeHolder"`
	ErrorLabel                 TextMeta                       `json:"errorLabel"`
	Validate                   bool                           `json:"validate"`
	SingleValidations          map[string]ValidationErrorMeta `json:"singleValidations"`
	MultipleValidations        map[string]ValidationErrorMeta `json:"multipleValidations"`
	ReplaceSingleValidations   bool                           `json:"replaceSingleValidations"`
	ReplaceMultipleValidations bool                           `json:"replaceMultipleValidations"`
	OmitLengthValidation       bool                           `json:"omitLengthValidation"`
	ShowManualDpi              *bool                          `json:"showManualDPI"`
	PreviewBack                string                         `json:"previewBack"`
	PreviewFront               string                         `json:"previewFront"`
	SubtitleCollapsed          TextMeta                       `json:"subtitleCollapsed"`
	SubtitleExpandable         TextMeta                       `json:"subtitleExpandable"`
	SuccessSubtitle            TextMeta                       `json:"successSubtitle"`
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
