package calculator

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

// You can define your meta properties here
type Meta struct {
	BottomSheet struct {
		Content []struct {
			Description *struct {
				Meta struct {
					Text          string `json:"text"`
					TextAlignment string `json:"textAlignment"`
					TextColor     string `json:"textColor"`
					TextSize      int    `json:"textSize"`
					WeightFont    string `json:"weightFont"`
				} `json:"meta"`
			} `json:"description,omitempty"`
			Title *struct {
				Meta struct {
					Text          string `json:"text"`
					TextAlignment string `json:"textAlignment"`
					TextColor     string `json:"textColor"`
					TextSize      int    `json:"textSize"`
					Underline     bool   `json:"underline,omitempty"`
					URL           string `json:"url,omitempty"`
					WeightFont    string `json:"weightFont"`
				} `json:"meta"`
			} `json:"title,omitempty"`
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
		TitleAction struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"titleAction"`
		IconAction struct {
			Meta struct {
				Icon string `json:"icon"`
			} `json:"meta"`
		} `json:"iconAction"`
	} `json:"bottomSheet"`
	Collection [][]struct {
		Description *struct {
			ID   string `json:"id,omitempty"`
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"description"`
		Title *struct {
			ID   string `json:"id,omitempty"`
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"title"`
	} `json:"collection"`
	ID             string   `json:"id"`
	IsEnable       bool     `json:"isEnable"`
	Required       bool     `json:"required"`
	SelectedValues []string `json:"selectedValues"`
	SliderAmount   struct {
		IsEditable     bool `json:"isEditable"`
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
					TextColor     string `json:"textColor"`
					TextSize      int    `json:"textSize"`
					WeightFont    string `json:"weightFont"`
					TextAlignment string `json:"textAlignment"`
				} `json:"meta"`
			} `json:"currency"`
			Meta struct {
				Text          string `json:"text"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
				TextAlignment string `json:"textAlignment"`
			} `json:"meta"`
			PlaceHolder struct {
				Meta struct {
					Text          string `json:"text"`
					TextColor     string `json:"textColor"`
					TextSize      int    `json:"textSize"`
					WeightFont    string `json:"weightFont"`
					TextAlignment string `json:"textAlignment"`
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
