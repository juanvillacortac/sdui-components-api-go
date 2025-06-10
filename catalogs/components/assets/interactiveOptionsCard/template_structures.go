package interactiveoptionscard

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type metaTextTemplate struct {
	Meta TextMeta `json:"meta"`
}

type InteractiveOptionsCardTemplate struct {
	ExpandableCard struct {
		Description *metaTextTemplate `json:"description"`
		HelpIcon    struct {
			SubtitleInfo *metaTextTemplate `json:"subtitleInfo"`
		} `json:"helpIcon"`
		LeftIcon *struct {
			Icon struct {
				ActiveIcon        *string `json:"activeIcon,omitempty"`
				ActiveTintColor   string  `json:"activeTintColor"`
				DefaultIcon       string  `json:"defaultIcon"`
				DefaultTintColor  string  `json:"defaultTintColor"`
				InactiveIcon      string  `json:"inactiveIcon"`
				InactiveTintColor string  `json:"inactiveTintColor"`
			} `json:"icon"`
		} `json:"leftIcon,omitempty"`
		RightIcon struct {
			Icon struct {
				ActiveIcon        *string `json:"activeIcon,omitempty"`
				ActiveTintColor   string  `json:"activeTintColor"`
				DefaultIcon       string  `json:"defaultIcon"`
				DefaultTintColor  string  `json:"defaultTintColor"`
				InactiveIcon      string  `json:"inactiveIcon"`
				InactiveTintColor string  `json:"inactiveTintColor"`
			} `json:"icon,omitempty"`
		} `json:"rightIcon"`
		SubtitleCollapsed  *metaTextTemplate `json:"subtitleCollapsed,omitempty"`
		SubtitleExpandable *metaTextTemplate `json:"subtitleExpandable"`
		SuccessSubtitle    *metaTextTemplate `json:"successSubtitle"`
		SuccessTitle       *metaTextTemplate `json:"successTitle"`
		Title              *metaTextTemplate `json:"title"`
		OptionsTitle       *metaTextTemplate `json:"optionsTitle"`
		Options            []struct {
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
		} `json:"options"`
	} `json:"expandableCard"`
	ID        string `json:"id"`
	IsEnabled bool   `json:"isEnabled"`
	Required  bool   `json:"required"`
	Type      string `json:"type"`
}

func (interactiveoptionscard InteractiveOptionsCardTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(interactiveoptionscard)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewInteractiveOptionsCardTemplateFromMap(data map[string]any) InteractiveOptionsCardTemplate {
	var interactiveoptionscard InteractiveOptionsCardTemplate
	if err := dynpages.UnmarshalMap(data, &interactiveoptionscard); err != nil {
		return InteractiveOptionsCardTemplate{}
	}
	return interactiveoptionscard
}
