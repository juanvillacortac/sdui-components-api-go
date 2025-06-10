package lottieanimationcard

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type LottieAnimationCardTemplate struct {
	ID                  string `json:"id"`
	LottieAnimationCard struct {
		Content map[string]any `json:"bottomSheetLabelList"`
		Meta    struct {
			AnimationSpeed float64 `json:"animationSpeed"`
			AnimationURL   string  `json:"animationURL"`
			BorderColor    string  `json:"borderColor"`
			Height         int     `json:"height"`
			LoopMode       bool    `json:"loopMode"`
			Width          int     `json:"width"`
		} `json:"meta"`
	} `json:"lottieAnimationCard"`
	Required bool   `json:"required"`
	Type     string `json:"type"`
}

func (lottieanimationcard LottieAnimationCardTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(lottieanimationcard)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewLottieAnimationCardTemplateFromMap(data map[string]any) LottieAnimationCardTemplate {
	var lottieanimationcard LottieAnimationCardTemplate
	if err := dynpages.UnmarshalMap(data, &lottieanimationcard); err != nil {
		return LottieAnimationCardTemplate{}
	}
	return lottieanimationcard
}
