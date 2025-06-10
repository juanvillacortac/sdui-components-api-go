package statusChip

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type StatusChipTemplate struct {
	ID     string `json:"id"`
	Status struct {
		Color    string `json:"color"`
		DotColor string `json:"dotColor"`
		Text     string `json:"text"`
	} `json:"status"`
	Type string `json:"type"`
}

func (statusChip StatusChipTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(statusChip)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewStatusChipTemplateFromMap(data map[string]any) StatusChipTemplate {
	var statusChip StatusChipTemplate
	if err := dynpages.UnmarshalMap(data, &statusChip); err != nil {
		return StatusChipTemplate{}
	}
	return statusChip
}
