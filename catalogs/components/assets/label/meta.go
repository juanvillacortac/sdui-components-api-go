package label

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type Meta struct {
	Text                string `json:"text"`
	SecondaryText       string `json:"secondaryText"`
	Alignment           string `json:"alignment"`
	Color               string `json:"color"`
	SecondaryColor      string `json:"secondaryColor"`
	FontSize            *int   `json:"fontSize"`
	FontWeight          string `json:"fontWeight"`
	SecondaryFontWeight string `json:"secondaryFontWeight"`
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
