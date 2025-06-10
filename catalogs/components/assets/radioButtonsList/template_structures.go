package radiobuttonslist

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type RadioButtonsListTemplate struct {
	ID               string `json:"id"`
	RadioButtonsList []any  `json:"radioButtonsList"`
	Type             string `json:"type"`
}

func (radiobuttonslist RadioButtonsListTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(radiobuttonslist)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewRadioButtonsListTemplateFromMap(data map[string]any) RadioButtonsListTemplate {
	var radiobuttonslist RadioButtonsListTemplate
	if err := dynpages.UnmarshalMap(data, &radiobuttonslist); err != nil {
		return RadioButtonsListTemplate{}
	}
	return radiobuttonslist
}
