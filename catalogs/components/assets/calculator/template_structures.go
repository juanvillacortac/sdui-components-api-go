package calculator

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type CalculatorTemplate struct {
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
			Title *struct {
				Meta struct {
					Text          string `json:"text"`
					TextAlignment string `json:"textAlignment"`
					TextColor     string `json:"textColor"`
					TextSize      int    `json:"textSize"`
					Underline     bool   `json:"underline"`
					WeightFont    string `json:"weightFont"`
				} `json:"meta"`
			} `json:"title,omitempty"`
		} `json:"content"`
		IconAction struct {
			Meta struct {
				Icon string `json:"icon"`
			} `json:"meta"`
		} `json:"iconAction"`
		Title struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"title"`
		TitleAction struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"titleAction"`
	} `json:"bottomSheet"`
	Collection [][]struct {
		Description struct {
			ID   string `json:"id"`
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"description"`
		Title struct {
			ID   string `json:"id"`
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"title"`
	} `json:"collection"`
	ID         string `json:"id"`
	IsEnable   bool   `json:"isEnable"`
	ListPicker struct {
		Items []struct {
			ID    int    `json:"id"`
			Value string `json:"value"`
		} `json:"items"`
		ParentID      string `json:"parentId"`
		SelectedValue struct {
			ID    int    `json:"id"`
			Value string `json:"value"`
		} `json:"selectedValue"`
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
	Required     bool `json:"required"`
	SliderAmount struct {
		ID             string `json:"id"`
		IsEditable     bool   `json:"isEditable"`
		MaxAmountTitle struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"maxAmountTitle"`
		Meta struct {
			InitialAmount float64 `json:"initialAmount"`
			MaxAmount     float64 `json:"maxAmount"`
			MaxTrackTint  string  `json:"maxTrackTint"`
			MinAmount     int     `json:"minAmount"`
			MinTrackTint  string  `json:"minTrackTint"`
			Range         int     `json:"range"`
		} `json:"meta"`
		MinAmountTitle struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"minAmountTitle"`
		QuotationAmount struct {
			Currency struct {
				Meta struct {
					Text          string `json:"text"`
					TextAlignment string `json:"textAlignment"`
					TextColor     string `json:"textColor"`
					TextSize      int    `json:"textSize"`
					WeightFont    string `json:"weightFont"`
				} `json:"meta"`
			} `json:"currency"`
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
			PlaceHolder struct {
				Meta struct {
					Text          string `json:"text"`
					TextAlignment string `json:"textAlignment"`
					TextColor     string `json:"textColor"`
					TextSize      int    `json:"textSize"`
					WeightFont    string `json:"weightFont"`
				} `json:"meta"`
			} `json:"placeHolder"`
		} `json:"quotationAmount"`
		Title struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"title"`
	} `json:"sliderAmount"`
	Type string `json:"type"`
}

func (calculator CalculatorTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(calculator)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewCalculatorTemplateFromMap(data map[string]any) CalculatorTemplate {
	var calculator CalculatorTemplate
	if err := dynpages.UnmarshalMap(data, &calculator); err != nil {
		return CalculatorTemplate{}
	}
	return calculator
}
