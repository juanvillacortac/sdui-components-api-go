package cardproductsselectorv2

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type CardProductsSelectorV2Template struct {
	HasSingleSelection bool   `json:"hasSingleSelection"`
	ID                 string `json:"id"`
	ProductItems       []struct {
		BodyDescription struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"bodyDescription"`
		BodySubtitle struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"bodySubtitle"`
		BodyTitle struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"bodyTitle"`
		HeaderSubtitle struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"headerSubtitle"`
		HeaderSubtitleSelected struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"headerSubtitleSelected"`
		HeaderTitle struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"headerTitle"`
		HeaderTitleSelected struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"headerTitleSelected"`
		Icon struct {
			Meta struct {
				Icon string `json:"icon"`
			} `json:"meta"`
		} `json:"icon"`
		ID                  string `json:"id"`
		InformativeHeadband struct {
			BottomSheetLabelList map[string]any `json:"bottomSheetLabelList"`
			Icon                 struct {
				Meta struct {
					Icon            string `json:"icon"`
					Gravity         string `json:"gravity"`
					ForegroundColor string `json:"foregroundColor"`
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
		} `json:"informativeHeadband"`
		IsSelected bool `json:"isSelected"`
	} `json:"productItems,omitempty"`
	Type string `json:"type"`
}

func (cardproductsselectorv2 CardProductsSelectorV2Template) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(cardproductsselectorv2)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewCardProductsSelectorV2TemplateFromMap(data map[string]any) CardProductsSelectorV2Template {
	var cardproductsselectorv2 CardProductsSelectorV2Template
	if err := dynpages.UnmarshalMap(data, &cardproductsselectorv2); err != nil {
		return CardProductsSelectorV2Template{}
	}
	return cardproductsselectorv2
}
