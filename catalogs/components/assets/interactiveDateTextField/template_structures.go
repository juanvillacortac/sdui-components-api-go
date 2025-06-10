package interactivedatetextfield

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type InteractiveDateTextFieldTemplate struct {
	DateFormat string `json:"dateFormat"`
	ErrorLabel struct {
		Meta struct {
			TextColor  string `json:"textColor"`
			TextSize   int    `json:"textSize"`
			WeightFont string `json:"weightFont"`
		} `json:"meta"`
	} `json:"errorLabel"`
	IconRight *struct {
		Meta struct {
			Icon string `json:"icon"`
		} `json:"meta"`
	} `json:"iconRight,omitempty"`
	ID                 string  `json:"id"`
	IsEnable           bool    `json:"isEnable"`
	CustomBorderColor  *string `json:"customBorderColor,omitempty"`
	KeyboardType       string  `json:"keyboardType"`
	MaxDate            *int    `json:"maxDate,omitempty"`
	MaxLength          int     `json:"maxLength"`
	MinDate            int     `json:"minDate"`
	MinLength          int     `json:"minLength"`
	MultipleValidation []any   `json:"multipleValidation"`
	Required           bool    `json:"required"`
	SingleValidation   []struct {
		ID          string `json:"id"`
		RegexInline string `json:"regexInline,omitempty"`
		Text        string `json:"text"`
	} `json:"singleValidation"`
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
			Text       string `json:"text"`
			TextColor  string `json:"textColor"`
			TextSize   int    `json:"textSize"`
			WeightFont string `json:"weightFont"`
		} `json:"meta"`
	} `json:"title"`
	Type             string `json:"type"`
	ValidationErrors []struct {
		ID          string `json:"id"`
		RegexInline string `json:"regexInline,omitempty"`
		Text        string `json:"text"`
	} `json:"validationErrors"`
	BottomSheet struct {
		Content []struct {
			Description struct {
				Meta struct {
					Text          string `json:"text"`
					TextAlignment string `json:"textAlignment"`
					TextColor     string `json:"textColor"`
					TextSize      int    `json:"textSize"`
					WeightFont    string `json:"weightFont"`
				} `json:"meta"`
			} `json:"description"`
			Title struct {
				Meta struct {
					Text          string `json:"text"`
					TextAlignment string `json:"textAlignment"`
					TextColor     string `json:"textColor"`
					TextSize      int    `json:"textSize"`
					WeightFont    string `json:"weightFont"`
				} `json:"meta"`
			} `json:"title"`
		} `json:"content"`
		Title struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"title"`
	} `json:"bottomSheet"`
}

func (interactivedatetextfield InteractiveDateTextFieldTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(interactivedatetextfield)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewInteractiveDateTextFieldTemplateFromMap(data map[string]any) InteractiveDateTextFieldTemplate {
	var interactivedatetextfield InteractiveDateTextFieldTemplate
	if err := dynpages.UnmarshalMap(data, &interactivedatetextfield); err != nil {
		return InteractiveDateTextFieldTemplate{}
	}
	return interactivedatetextfield
}
