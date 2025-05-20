package button

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type ButtonTemplate struct {
	Text string `json:"text" yaml:"text"`
	Type string `json:"type" yaml:"type"`
}

func (button ButtonTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(button)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewButtonTemplateFromMap(data map[string]any) ButtonTemplate {
	var button ButtonTemplate
	if err := dynpages.UnmarshalMap(data, &button); err != nil {
		return ButtonTemplate{}
	}
	return button
}
