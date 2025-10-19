package interactiveselfiecard

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type InteractiveSelfieCardTemplate struct {
	ExpandableCard struct {
		Description struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"description"`
		ErrorSubtitle struct {
			Meta struct {
				Text       string `json:"text"`
				TextColor  string `json:"textColor"`
				TextSize   int    `json:"textSize"`
				WeightFont string `json:"weightFont"`
			} `json:"meta"`
		} `json:"errorSubtitle"`
		ErrorSubtitleExpandable struct {
			Meta struct {
				Text       string `json:"text"`
				TextColor  string `json:"textColor"`
				TextSize   int    `json:"textSize"`
				WeightFont string `json:"weightFont"`
			} `json:"meta"`
		} `json:"errorSubtitleExpandable"`
		ErrorTitle struct {
			Meta struct {
				Text       string `json:"text"`
				TextColor  string `json:"textColor"`
				TextSize   int    `json:"textSize"`
				WeightFont string `json:"weightFont"`
			} `json:"meta"`
		} `json:"errorTitle"`
		Icon struct {
			Meta struct {
				Icon string `json:"icon"`
			} `json:"meta"`
		} `json:"icon"`
		Preview struct {
			PlaceHolder *struct {
				Icon string `json:"icon"`
			} `json:"placeHolder,omitempty"`
			Value *string `json:"value,omitempty"`
		} `json:"preview"`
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
		SuccessSubtitleCollapse struct {
			Meta struct {
				Text       string `json:"text"`
				TextColor  string `json:"textColor"`
				TextSize   int    `json:"textSize"`
				WeightFont string `json:"weightFont"`
			} `json:"meta"`
		} `json:"successSubtitleCollapse"`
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
	ID                string `json:"id"`
	IsEnable          bool   `json:"isEnable"`
	Required          bool   `json:"required"`
	ShouldRecordVideo *bool  `json:"shouldRecordVideo,omitempty"`
	Type              string `json:"type"`
	Value             string `json:"value"`
}

func (interactiveselfiecard InteractiveSelfieCardTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(interactiveselfiecard)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewInteractiveSelfieCardTemplateFromMap(data map[string]any) InteractiveSelfieCardTemplate {
	var interactiveselfiecard InteractiveSelfieCardTemplate
	if err := dynpages.UnmarshalMap(data, &interactiveselfiecard); err != nil {
		return InteractiveSelfieCardTemplate{}
	}
	return interactiveselfiecard
}
