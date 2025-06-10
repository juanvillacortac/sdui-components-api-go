package lottieAnimation

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

// You can define your meta properties here
type Meta struct {
	ID              string `json:"id"`
	Required        *bool  `json:"required,omitempty"`
	LottieAnimation struct {
		AnimationSpeed *float64 `json:"animationSpeed"`
		AnimationURL   string   `json:"animationURL"`
		Height         *int     `json:"height"`
		LoopMode       *bool    `json:"loopMode"`
		Width          *int     `json:"width"`
	} `json:"lottieAnimation"`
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
