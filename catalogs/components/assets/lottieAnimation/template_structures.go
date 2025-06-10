package lottieAnimation

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type LottieAnimationTemplate struct {
	ID              string `json:"id"`
	LottieAnimation struct {
		Meta struct {
			AnimationSpeed float64 `json:"animationSpeed"`
			AnimationURL   string  `json:"animationURL"`
			Height         int     `json:"height"`
			LoopMode       bool    `json:"loopMode"`
			Width          int     `json:"width"`
		} `json:"meta"`
	} `json:"lottieAnimation"`
	Required bool   `json:"required"`
	Type     string `json:"type"`
}

func (lottieanimation LottieAnimationTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(lottieanimation)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewLottieAnimationTemplateFromMap(data map[string]any) LottieAnimationTemplate {
	var lottieanimation LottieAnimationTemplate
	if err := dynpages.UnmarshalMap(data, &lottieanimation); err != nil {
		return LottieAnimationTemplate{}
	}
	return lottieanimation
}
