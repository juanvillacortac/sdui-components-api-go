package cardoptionsselector

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type CardOptionsSelectorTemplate struct {
	ID          string `json:"id"`
	OptionItems []struct {
		Description struct {
			Meta struct {
				SecondaryTexts      []string `json:"secondaryTexts,omitempty"`
				SecondaryTextColor  string   `json:"secondaryTextColor"`
				SecondaryWeightFont string   `json:"secondaryWeightFont"`
				Text                string   `json:"text"`
				TextAlignment       string   `json:"textAlignment"`
				TextColor           string   `json:"textColor"`
				TextSize            int      `json:"textSize"`
				WeightFont          string   `json:"weightFont"`
			} `json:"meta"`
		} `json:"description"`
		Icon struct {
			Meta struct {
				Icon string `json:"icon"`
			} `json:"meta"`
		} `json:"icon"`
		ID         string `json:"id"`
		IsSelected bool   `json:"isSelected"`
		Subtitle   struct {
			Meta struct {
				SecondaryTexts      []string `json:"secondaryTexts,omitempty"`
				SecondaryTextColor  string   `json:"secondaryTextColor"`
				SecondaryWeightFont string   `json:"secondaryWeightFont"`
				Text                string   `json:"text"`
				TextAlignment       string   `json:"textAlignment"`
				TextColor           string   `json:"textColor"`
				TextSize            int      `json:"textSize"`
				WeightFont          string   `json:"weightFont"`
			} `json:"meta"`
		} `json:"subtitle"`
		SubtitleSelected struct {
			Meta struct {
				SecondaryTexts      []string `json:"secondaryTexts,omitempty"`
				SecondaryTextColor  string   `json:"secondaryTextColor"`
				SecondaryWeightFont string   `json:"secondaryWeightFont"`
				Text                string   `json:"text"`
				TextAlignment       string   `json:"textAlignment"`
				TextColor           string   `json:"textColor"`
				TextSize            int      `json:"textSize"`
				WeightFont          string   `json:"weightFont"`
			} `json:"meta"`
		} `json:"subtitleSelected"`
		Title struct {
			Meta struct {
				SecondaryTexts      []string `json:"secondaryTexts,omitempty"`
				SecondaryTextColor  string   `json:"secondaryTextColor"`
				SecondaryWeightFont string   `json:"secondaryWeightFont"`
				Text                string   `json:"text"`
				TextAlignment       string   `json:"textAlignment"`
				TextColor           string   `json:"textColor"`
				TextSize            int      `json:"textSize"`
				WeightFont          string   `json:"weightFont"`
			} `json:"meta"`
		} `json:"title"`
	} `json:"optionItems,omitempty"`
	Type string `json:"type"`
}

func (cardoptionsselector CardOptionsSelectorTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(cardoptionsselector)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewCardOptionsSelectorTemplateFromMap(data map[string]any) CardOptionsSelectorTemplate {
	var cardoptionsselector CardOptionsSelectorTemplate
	if err := dynpages.UnmarshalMap(data, &cardoptionsselector); err != nil {
		return CardOptionsSelectorTemplate{}
	}
	return cardoptionsselector
}
