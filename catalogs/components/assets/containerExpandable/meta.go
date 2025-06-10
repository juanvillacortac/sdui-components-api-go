package containerexpandable

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

// You can define your meta properties here
type Meta struct {
	ID       string        `json:"id"`
	IsEnable bool          `json:"isEnable"`
	Required bool          `json:"required"`
	Sections []MetaSection `json:"sections"`
	Type     string        `json:"type"`
}

type MetaSection struct {
	Container   []dynpages.PageComponent `json:"container"`
	Description string                `json:"description"`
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
