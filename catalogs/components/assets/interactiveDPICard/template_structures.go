package interactivedpicard

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type InteractiveDpicardTemplate struct {
	ExpandableCard struct {
		ErrorSubtitle struct {
			Meta struct {
				Text       string `json:"text"`
				TextColor  string `json:"textColor"`
				TextSize   int    `json:"textSize"`
				WeightFont string `json:"weightFont"`
			} `json:"meta"`
		} `json:"errorSubtitle"`
		ErrorTitle struct {
			Meta struct {
				Text       string `json:"text"`
				TextColor  string `json:"textColor"`
				TextSize   int    `json:"textSize"`
				WeightFont string `json:"weightFont"`
			} `json:"meta"`
		} `json:"errorTitle"`
		HelpIcon struct {
			SubtitleInfo struct {
				Meta struct {
					Text       string `json:"text"`
					TextColor  string `json:"textColor"`
					TextSize   int    `json:"textSize"`
					WeightFont string `json:"weightFont"`
				} `json:"meta"`
			} `json:"subtitleInfo"`
		} `json:"helpIcon"`
		Icon *struct {
			Meta struct {
				Icon string `json:"icon"`
			} `json:"meta"`
		} `json:"icon,omitempty"`
		InteractiveTextField struct {
			ErrorLabel struct {
				Meta struct {
					TextColor  string `json:"textColor"`
					TextSize   int    `json:"textSize"`
					WeightFont string `json:"weightFont"`
				} `json:"meta"`
			} `json:"errorLabel"`
			KeyboardType       string `json:"keyboardType"`
			MaxLength          int    `json:"maxLength"`
			MinLength          int    `json:"minLength"`
			MultipleValidation []any  `json:"multipleValidation"`
			Regex              string `json:"regex"`
			SingleValidation   []struct {
				ID          string `json:"id"`
				RegexInline string `json:"regexInline,omitempty"`
				Text        string `json:"text"`
			} `json:"singleValidation"`
			TextField struct {
				Icon *struct {
					Meta struct {
						Icon string `json:"icon"`
					} `json:"meta"`
				} `json:"icon,omitempty"`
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
			ValidationErrors []struct {
				ID          string `json:"id"`
				RegexInline string `json:"regexInline,omitempty"`
				Text        string `json:"text"`
			} `json:"validationErrors"`
		} `json:"interactiveTextField"`
		PreviewBack struct {
			PlaceHolder *struct {
				Icon string `json:"icon"`
			} `json:"placeHolder,omitempty"`
			ID    string  `json:"id"`
			Value *string `json:"value,omitempty"`
		} `json:"previewBack"`
		PreviewFront struct {
			PlaceHolder *struct {
				Icon string `json:"icon"`
			} `json:"placeHolder,omitempty"`
			ID    string  `json:"id"`
			Value *string `json:"value,omitempty"`
		} `json:"previewFront"`
		SubtitleCollapsed struct {
			Meta struct {
				Text       string `json:"text"`
				TextColor  string `json:"textColor"`
				TextSize   int    `json:"textSize"`
				WeightFont string `json:"weightFont"`
			} `json:"meta"`
		} `json:"subtitleCollapsed"`
		SubtitleExpandable struct {
			Meta struct {
				Text       string `json:"text"`
				TextColor  string `json:"textColor"`
				TextSize   int    `json:"textSize"`
				WeightFont string `json:"weightFont"`
			} `json:"meta"`
		} `json:"subtitleExpandable"`
		SuccessSubtitle struct {
			Meta struct {
				Text       string `json:"text"`
				TextColor  string `json:"textColor"`
				TextSize   int    `json:"textSize"`
				WeightFont string `json:"weightFont"`
			} `json:"meta"`
		} `json:"successSubtitle"`
		SuccessTitle struct {
			Meta struct {
				Text       string `json:"text"`
				TextColor  string `json:"textColor"`
				TextSize   int    `json:"textSize"`
				WeightFont string `json:"weightFont"`
			} `json:"meta"`
		} `json:"successTitle"`
		Title struct {
			Meta struct {
				Text       string `json:"text"`
				TextColor  string `json:"textColor"`
				TextSize   int    `json:"textSize"`
				WeightFont string `json:"weightFont"`
			} `json:"meta"`
		} `json:"title"`
	} `json:"expandableCard"`
	ID            string `json:"id"`
	IsEnable      bool   `json:"isEnable"`
	Required      bool   `json:"required"`
	ShowManualDpi bool   `json:"showManualDPI"`
	Type          string `json:"type"`
	Value         string `json:"value"`
}

func (interactivedpicard InteractiveDpicardTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(interactivedpicard)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewInteractiveDpicardTemplateFromMap(data map[string]any) InteractiveDpicardTemplate {
	var interactivedpicard InteractiveDpicardTemplate
	if err := dynpages.UnmarshalMap(data, &interactivedpicard); err != nil {
		return InteractiveDpicardTemplate{}
	}
	return interactivedpicard
}
