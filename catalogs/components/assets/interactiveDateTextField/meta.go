package interactivedatetextfield

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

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
	DateFormat string `json:"dateFormat"`
	ErrorLabel struct {
		Meta struct {
			TextColor  string `json:"textColor"`
			TextSize   int    `json:"textSize"`
			WeightFont string `json:"weightFont"`
		} `json:"meta"`
	} `json:"errorLabel"`
	IconRight struct {
		Meta struct {
			Icon string `json:"icon"`
			Type string `json:"type"`
		} `json:"meta"`
	} `json:"iconRight"`
	ID                string  `json:"id"`
	IsEnable          bool    `json:"isEnable"`
	KeyboardType      string  `json:"keyboardType"`
	MaxDate           int     `json:"maxDate"`
	MaxLength         int     `json:"maxLength"`
	MinDate           int     `json:"minDate"`
	MinLength         int     `json:"minLength"`
	CustomBorderColor *string `json:"customBorderColor,omitempty"`
	Regex             string  `json:"regex"`
	Required          bool    `json:"required"`
	TextField         struct {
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
	SingleValidations          map[string]ValidationErrorMeta `json:"singleValidations"`
	MultipleValidations        map[string]ValidationErrorMeta `json:"multipleValidations"`
	ReplaceSingleValidations   bool                           `json:"replaceSingleValidations"`
	ReplaceMultipleValidations bool                           `json:"replaceMultipleValidations"`
	OmitLengthValidation       bool                           `json:"omitLengthValidation"`
	BottomSheetLiteral         map[string]any                 `json:"bottomSheetLiteral"`
	BottomSheet                struct {
		Content []struct {
			Description *struct {
				Meta struct {
					Text          string `json:"text"`
					TextAlignment string `json:"textAlignment"`
					TextColor     string `json:"textColor"`
					TextSize      int    `json:"textSize"`
					WeightFont    string `json:"weightFont"`
				} `json:"meta"`
			} `json:"description"`
			Title *struct {
				Meta struct {
					Text          string `json:"text"`
					TextAlignment string `json:"textAlignment"`
					TextColor     string `json:"textColor"`
					TextSize      int    `json:"textSize"`
					WeightFont    string `json:"weightFont"`
				} `json:"meta"`
			} `json:"title"`
		} `json:"content"`
		Title *struct {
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
