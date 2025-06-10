package imagecontainer

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type ImageMeta struct {
	ScaleType string `json:"scaleType"`
	Alignment string `json:"alignment"`
	Icon      string `json:"icon"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
}

type Meta struct {
	ID       string    `json:"id"`
	Required *bool     `json:"required"`
	Image    ImageMeta `json:"image"`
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
