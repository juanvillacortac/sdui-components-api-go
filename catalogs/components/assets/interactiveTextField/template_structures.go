package interactivetextfield

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type InteractiveTextFieldTemplate struct {
	HelpIcon *struct {
		SubtitleInfo struct {
			Meta struct {
				Text       string `json:"text"`
				TextColor  string `json:"textColor"`
				TextSize   int    `json:"textSize"`
				WeightFont string `json:"weightFont"`
			} `json:"meta"`
		} `json:"subtitleInfo"`
	} `json:"helpIcon,omitempty"`
	SingleValidation []struct {
		ID          string `json:"id"`
		RegexInline string `json:"regexInline,omitempty"`
		Text        string `json:"text"`
	} `json:"singleValidation,omitempty"`
	Subtitle *struct {
		Meta struct {
			Text          string  `json:"text"`
			TextAlignment *string `json:"textAlignment,omitempty"`
			TextColor     string  `json:"textColor"`
			TextSize      int     `json:"textSize"`
			WeightFont    string  `json:"weightFont"`
		} `json:"meta"`
	} `json:"subtitle,omitempty"`
	AutocapitalizationType *string `json:"autocapitalizationType,omitempty"`
	CustomBorderColor      *string `json:"customBorderColor,omitempty"`
	ErrorLabel             struct {
		Meta struct {
			TextColor  string `json:"textColor"`
			TextSize   int    `json:"textSize"`
			WeightFont string `json:"weightFont"`
		} `json:"meta"`
	} `json:"errorLabel"`
	ID                 string `json:"id"`
	IsEnable           bool   `json:"isEnable"`
	KeyboardType       string `json:"keyboardType"`
	MaxLength          int    `json:"maxLength"`
	MinLength          int    `json:"minLength"`
	MultipleValidation []struct {
		ID          string `json:"id"`
		RegexInline string `json:"regexInline,omitempty"`
		Text        string `json:"text"`
	} `json:"multipleValidation,omitempty"`
	Regex     string `json:"regex"`
	Required  bool   `json:"required"`
	TextField struct {
		Meta struct {
			Text       string `json:"text"`
			TextColor  string `json:"textColor"`
			TextSize   int    `json:"textSize"`
			WeightFont string `json:"weightFont"`
		} `json:"meta"`
		PlaceHolder struct {
			Meta struct {
				Text       string `json:"text"`
				TextColor  string `json:"textColor"`
				TextSize   int    `json:"textSize"`
				WeightFont string `json:"weightFont"`
			} `json:"meta"`
		} `json:"placeHolder"`
	} `json:"textField"`
	Title struct {
		Meta struct {
			Text          string  `json:"text"`
			TextAlignment *string `json:"textAlignment,omitempty"`
			TextColor     string  `json:"textColor"`
			TextSize      int     `json:"textSize"`
			WeightFont    string  `json:"weightFont"`
		} `json:"meta"`
	} `json:"title"`
	Type string `json:"type"`
}

func (interactivetextfield InteractiveTextFieldTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(interactivetextfield)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewInteractiveTextFieldTemplateFromMap(data map[string]any) InteractiveTextFieldTemplate {
	var interactivetextfield InteractiveTextFieldTemplate
	if err := dynpages.UnmarshalMap(data, &interactivetextfield); err != nil {
		return InteractiveTextFieldTemplate{}
	}
	return interactivetextfield
}
