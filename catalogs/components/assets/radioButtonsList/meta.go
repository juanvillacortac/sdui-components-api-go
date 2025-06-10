package radiobuttonslist

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type Meta struct {
	ID    string                `json:"id"`
	Items []dynpages.PageComponent `json:"items"`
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
