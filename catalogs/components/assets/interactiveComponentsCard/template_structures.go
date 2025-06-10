package interactivecomponentscard

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type metaTextTemplate struct {
	Meta TextMeta `json:"meta"`
}

type helpIconTemplate struct {
	SubtitleInfo metaTextTemplate `json:"subtitleInfo"`
}

type InteractiveComponentsCardTemplate struct {
	ComponentCard struct {
		Components         []any             `json:"components"`
		ErrorSubtitle      metaTextTemplate  `json:"errorSubtitle"`
		ErrorTitle         metaTextTemplate  `json:"errorTitle"`
		HelpIcon           *helpIconTemplate `json:"helpIcon,omitempty"`
		IsCollapsed        bool              `json:"isCollapsed"`
		SubtitleCollapsed  *metaTextTemplate `json:"subtitleCollapsed,omitempty"`
		SubtitleExpandable *metaTextTemplate `json:"subtitleExpandable,omitempty"`
		Title              metaTextTemplate  `json:"title"`
	} `json:"componentCard"`
	ID   string `json:"id"`
	Type string `json:"type"`
}

func (interactivecomponentscard InteractiveComponentsCardTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(interactivecomponentscard)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewInteractiveComponentsCardTemplateFromMap(data map[string]any) InteractiveComponentsCardTemplate {
	var interactivecomponentscard InteractiveComponentsCardTemplate
	if err := dynpages.UnmarshalMap(data, &interactivecomponentscard); err != nil {
		return InteractiveComponentsCardTemplate{}
	}
	return interactivecomponentscard
}
