package separator

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type SeparatorTemplate struct {
	ID        string `json:"id"`
	Separator struct {
		ForegroundColor string `json:"foregroundColor"`
		Height          int    `json:"height"`
	} `json:"separator"`
	Type string `json:"type"`
}

func (separator SeparatorTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(separator)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewSeparatorTemplateFromMap(data map[string]any) SeparatorTemplate {
	var separator SeparatorTemplate
	if err := dynpages.UnmarshalMap(data, &separator); err != nil {
		return SeparatorTemplate{}
	}
	return separator
}
