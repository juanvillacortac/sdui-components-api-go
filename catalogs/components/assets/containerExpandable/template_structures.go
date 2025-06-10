package containerexpandable

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type ContainerExpandableTemplate struct {
	ID       string    `json:"id"`
	IsEnable bool      `json:"isEnable"`
	Required bool      `json:"required"`
	Sections []Section `json:"sections"`
	Type     string    `json:"type"`
}

type Section struct {
	Container   []any  `json:"container"`
	Description string `json:"description"`
}

func (containerexpandable ContainerExpandableTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(containerexpandable)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewContainerExpandableTemplateFromMap(data map[string]any) ContainerExpandableTemplate {
	var containerexpandable ContainerExpandableTemplate
	if err := dynpages.UnmarshalMap(data, &containerexpandable); err != nil {
		return ContainerExpandableTemplate{}
	}
	return containerexpandable
}
