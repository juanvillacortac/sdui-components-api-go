package cardproductsselector

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type CardProductsSelectorTemplate struct {
	ID           string `json:"id"`
	ProductItems []struct {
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
			Content struct {
				LabelList struct {
					Labels []struct {
						ID    string `json:"id"`
						Label struct {
							Meta struct {
								Text          string `json:"text"`
								TextAlignment string `json:"textAlignment"`
								TextColor     string `json:"textColor"`
								TextSize      int    `json:"textSize"`
								WeightFont    string `json:"weightFont"`
							} `json:"meta"`
						} `json:"label"`
						Type string `json:"type"`
					} `json:"labels"`
					Symbol      string `json:"symbol"`
					SymbolColor string `json:"symbolColor"`
				} `json:"labelList"`
				Subtitle struct {
					Meta struct {
						Text          string `json:"text"`
						TextAlignment string `json:"textAlignment"`
						TextColor     string `json:"textColor"`
						TextSize      int    `json:"textSize"`
						WeightFont    string `json:"weightFont"`
					} `json:"meta"`
				} `json:"subtitle"`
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
			Icon struct {
				Meta struct {
					Icon string `json:"icon"`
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

func (cardproductsselector CardProductsSelectorTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(cardproductsselector)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewCardProductsSelectorTemplateFromMap(data map[string]any) CardProductsSelectorTemplate {
	var cardproductsselector CardProductsSelectorTemplate
	if err := dynpages.UnmarshalMap(data, &cardproductsselector); err != nil {
		return CardProductsSelectorTemplate{}
	}
	return cardproductsselector
}
