package lottieanimationcard

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

// You can define your meta properties here
// This structure will be used to automatically
// generate a JSON Schema for documentation or external purposes
type Meta struct {
	ID                  string `json:"id"`
	Required            bool   `json:"required"`
	LottieAnimationCard struct {
		Content map[string]any `json:"content"`
		Meta    struct {
			AnimationSpeed float64 `json:"animationSpeed"`
			AnimationURL   string  `json:"animationURL"`
			BorderColor    string  `json:"borderColor"`
			Height         int     `json:"height"`
			LoopMode       bool    `json:"loopMode"`
			Width          int     `json:"width"`
		} `json:"meta"`
	} `json:"lottieAnimationCard"`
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
