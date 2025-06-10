package credolabdata

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type CredolabDataTemplate struct {
	Type string `json:"type"`
	Id   string `json:"id"`
}

func (credolabdata CredolabDataTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(credolabdata)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewCredolabDataTemplateFromMap(data map[string]any) CredolabDataTemplate {
	var credolabdata CredolabDataTemplate
	if err := dynpages.UnmarshalMap(data, &credolabdata); err != nil {
		return CredolabDataTemplate{}
	}
	return credolabdata
}
