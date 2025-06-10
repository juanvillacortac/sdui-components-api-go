package labellist

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type LabelListMeta struct {
	SymbolColor string                `json:"symbolColor"`
	Symbol      string                `json:"symbol"`
	Labels      []dynpages.PageComponent `json:"labels"`
}

type Meta struct {
	ID        string        `json:"id"`
	LabelList LabelListMeta `json:"labelList"`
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
