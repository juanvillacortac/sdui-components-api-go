package cardoptionsselector

type TextTemplateValues = struct {
	SecondaryTexts      []string `json:"secondaryTexts,omitempty"`
	SecondaryTextColor  string   `json:"secondaryTextColor"`
	SecondaryWeightFont string   `json:"secondaryWeightFont"`
	Text                string   `json:"text"`
	TextAlignment       string   `json:"textAlignment"`
	TextColor           string   `json:"textColor"`
	TextSize            int      `json:"textSize"`
	WeightFont          string   `json:"weightFont"`
}

type OptionItem = struct {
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
}
