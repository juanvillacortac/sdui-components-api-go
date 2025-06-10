package interactiveflowselector

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type Label struct {
	Meta struct {
		SecondaryText      string `json:"secondaryText"`
		SecondaryTextColor string `json:"secondaryTextColor"`
		Text               string `json:"text"`
		TextAlignment      string `json:"textAlignment"`
		TextColor          string `json:"textColor"`
		TextSize           *int   `json:"textSize"`
		WeightFont         string `json:"weightFont"`
		DisabledTextColor  string `json:"disabledTextColor"`
	} `json:"meta"`
}

type Items struct {
	ID            string `json:"id"`
	Icon          string `json:"icon"`
	Label         Label  `json:"label"`
	IsSelected    bool   `json:"isSelected"`
	IsEnabled     bool   `json:"isEnabled"`
	DisabledColor string `json:"disabledColor"`
}

type InteractiveSelector struct {
	HasSingleSelection bool    `json:"hasSingleSelection"`
	Items              []Items `json:"items"`
}

type InteractiveFlowSelectorTemplate struct {
	InteractiveSelector InteractiveSelector `json:"interactiveSelector"`
	ID                  string              `json:"id"`
	Type                string              `json:"type"`
	Required            bool                `json:"required"`
}

func (interactiveflowselector InteractiveFlowSelectorTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(interactiveflowselector)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewInteractiveFlowSelectorTemplateFromMap(data map[string]any) InteractiveFlowSelectorTemplate {
	var interactiveflowselector InteractiveFlowSelectorTemplate
	if err := dynpages.UnmarshalMap(data, &interactiveflowselector); err != nil {
		return InteractiveFlowSelectorTemplate{}
	}
	return interactiveflowselector
}
