package interactivecard

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type InteractiveCardTemplate struct {
	Card struct {
		Horizontal struct {
			Image     string `json:"image"`
			IsDefault bool   `json:"isDefault"`
		} `json:"horizontal"`
		ID       string `json:"id"`
		Vertical struct {
			Image     string `json:"image"`
			IsDefault bool   `json:"isDefault"`
		} `json:"vertical"`
	} `json:"card"`
	ID                   string `json:"id"`
	InteractiveTextField struct {
		ErrorLabel struct {
			Meta struct {
				TextColor  string `json:"textColor"`
				TextSize   int    `json:"textSize"`
				WeightFont string `json:"weightFont"`
			} `json:"meta"`
		} `json:"errorLabel"`
		ID               string `json:"id"`
		IsEnable         bool   `json:"isEnable"`
		KeyboardType     string `json:"keyboardType"`
		MaxLength        int    `json:"maxLength"`
		MinLength        int    `json:"minLength"`
		Regex            string `json:"regex"`
		Required         bool   `json:"required"`
		Type             string `json:"type"`
		SingleValidation []struct {
			ID          string `json:"id"`
			Text        string `json:"text"`
			RegexInline string `json:"regexInline"`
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
		Value string `json:"value"`
	} `json:"interactiveTextField"`
	LabelIcon struct {
		Icon struct {
			Meta struct {
				ForegroundColor string `json:"foregroundColor"`
				Gravity         string `json:"gravity"`
				Icon            string `json:"icon"`
			} `json:"meta"`
		} `json:"icon"`
		Label struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"label"`
	} `json:"labelIcon"`
	Type string `json:"type"`
}

func (interactivecard InteractiveCardTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(interactivecard)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewInteractiveCardTemplateFromMap(data map[string]any) InteractiveCardTemplate {
	var interactivecard InteractiveCardTemplate
	if err := dynpages.UnmarshalMap(data, &interactivecard); err != nil {
		return InteractiveCardTemplate{}
	}
	return interactivecard
}
