package interactivetextfieldscard

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type InteractiveTextFieldsCardTemplate struct {
	ExpandableCard struct {
		HelpIcon *struct {
			SubtitleInfo struct {
				Meta struct {
					Text       string `json:"text"`
					TextColor  string `json:"textColor"`
					TextSize   int    `json:"textSize"`
					WeightFont string `json:"weightFont"`
				} `json:"meta"`
			} `json:"subtitleInfo"`
		} `json:"helpIcon,omitempty"`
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
		OptionsEditText   []any `json:"optionsEditText,omitempty"`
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
	Icon *struct {
		Meta struct {
			Icon string `json:"icon"`
		} `json:"meta"`
	} `json:"icon,omitempty"`
	ID       string `json:"id"`
	IsEnable bool   `json:"isEnable"`
	Required bool   `json:"required"`
	Type     string `json:"type"`
}

func (interactivetextfieldscard InteractiveTextFieldsCardTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(interactivetextfieldscard)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewInteractiveTextFieldsCardTemplateFromMap(data map[string]any) InteractiveTextFieldsCardTemplate {
	var interactivetextfieldscard InteractiveTextFieldsCardTemplate
	if err := dynpages.UnmarshalMap(data, &interactivetextfieldscard); err != nil {
		return InteractiveTextFieldsCardTemplate{}
	}
	return interactivetextfieldscard
}
