package multiplecurrencyinputs

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type MultipleCurrencyInputsTemplate struct {
	AddButton struct {
		Title struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"title"`
	} `json:"addButton"`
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
	CurrencyInputsValues []any `json:"currencyInputsValues"`
	ErrorLabel           struct {
		Meta struct {
			Text          string `json:"text"`
			TextAlignment string `json:"textAlignment"`
			TextColor     string `json:"textColor"`
			TextSize      int    `json:"textSize"`
			WeightFont    string `json:"weightFont"`
		} `json:"meta"`
	} `json:"errorLabel"`
	ID             string `json:"id"`
	LimitComponent int    `json:"limitComponent"`
	ListPicker     struct {
		Items []any `json:"items"`
		Title struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"title"`
	} `json:"listPicker"`
	TextField struct {
		KeyboardType string `json:"keyboardType"`
		MaxLength    int    `json:"maxLength"`
		Meta         struct {
			Text          string `json:"text"`
			TextAlignment string `json:"textAlignment"`
			TextColor     string `json:"textColor"`
			TextSize      int    `json:"textSize"`
			WeightFont    string `json:"weightFont"`
		} `json:"meta"`
		MinLength   int `json:"minLength"`
		PlaceHolder struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"placeHolder"`
		Regex       string `json:"regex"`
		RegexInline string `json:"regexInline"`
		Value       string `json:"value"`
	} `json:"textField"`
	Title struct {
		Meta struct {
			Text          string `json:"text"`
			TextAlignment string `json:"textAlignment"`
			TextColor     string `json:"textColor"`
			TextSize      int    `json:"textSize"`
			WeightFont    string `json:"weightFont"`
		} `json:"meta"`
	} `json:"title"`
	Type             string `json:"type"`
	ValidationErrors []struct {
		ID          string `json:"id"`
		RegexInline string `json:"regexInline,omitempty"`
		Text        string `json:"text"`
	} `json:"validationErrors"`
}

func (multiplecurrencyinputs MultipleCurrencyInputsTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(multiplecurrencyinputs)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewMultipleCurrencyInputsTemplateFromMap(data map[string]any) MultipleCurrencyInputsTemplate {
	var multiplecurrencyinputs MultipleCurrencyInputsTemplate
	if err := dynpages.UnmarshalMap(data, &multiplecurrencyinputs); err != nil {
		return MultipleCurrencyInputsTemplate{}
	}
	return multiplecurrencyinputs
}
