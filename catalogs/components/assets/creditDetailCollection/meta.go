package creditdetailcollection

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

// You can define your meta properties here
type Meta struct {
	ID                    string                `json:"id"`
	Required              *bool                 `json:"required"`
	SummaryQuotationCards []dynpages.PageComponent `json:"summaryQuotationCards"`
	Type                  string                `json:"type"`
	Checkbox              *dynpages.PageComponent  `json:"checkbox"`
	CheckboxWithLink      *dynpages.PageComponent  `json:"checkboxWithLink"`
}

func (meta Meta) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(meta)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewMetaFromMap(data map[string]any) Meta {
	var meta Meta
	if err := dynpages.UnmarshalMap(data, &meta); err != nil {
		return Meta{}
	}
	return meta
}
