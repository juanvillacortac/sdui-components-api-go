package phonenumbertextfield

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type PhoneNumberTextFieldTemplate struct {
	BottomSheet       map[string]any `json:"bottomSheet,omitempty"`
	CustomBorderColor *string        `json:"customBorderColor,omitempty"`
	ErrorLabel        struct {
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
	ID               string `json:"id"`
	IsEnable         bool   `json:"isEnable"`
	KeyboardType     string `json:"keyboardType"`
	MaxLength        int    `json:"maxLength"`
	MinLength        int    `json:"minLength"`
	Regex            string `json:"regex"`
	Required         bool   `json:"required"`
	SingleValidation []struct {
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
		PrefixIcon *string `json:"prefixIcon,omitempty"`
		PrefixText struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"prefixText"`
	} `json:"textField"`
	Title struct {
		Meta struct {
			Text       string `json:"text"`
			TextColor  string `json:"textColor"`
			TextSize   int    `json:"textSize"`
			WeightFont string `json:"weightFont"`
		} `json:"meta"`
	} `json:"title"`
	Type string `json:"type"`
}

func (phonenumbertextfield PhoneNumberTextFieldTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(phonenumbertextfield)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewPhoneNumberTextFieldTemplateFromMap(data map[string]any) PhoneNumberTextFieldTemplate {
	var phonenumbertextfield PhoneNumberTextFieldTemplate
	if err := dynpages.UnmarshalMap(data, &phonenumbertextfield); err != nil {
		return PhoneNumberTextFieldTemplate{}
	}
	return phonenumbertextfield
}
