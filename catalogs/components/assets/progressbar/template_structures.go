package progressbar

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type ProgressbarTemplate struct {
	ID          string `json:"id"`
	Progressbar struct {
		Meta struct {
			BarBackgroundColor string `json:"barBackgroundColor"`
			BarColor           string `json:"barColor"`
			Step               int    `json:"step"`
			TotalSteps         int    `json:"totalSteps"`
		} `json:"meta"`
		Title struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"title"`
	} `json:"progressbar"`
	Required bool   `json:"required"`
	Type     string `json:"type"`
}

func (progressbar ProgressbarTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(progressbar)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewProgressbarTemplateFromMap(data map[string]any) ProgressbarTemplate {
	var progressbar ProgressbarTemplate
	if err := dynpages.UnmarshalMap(data, &progressbar); err != nil {
		return ProgressbarTemplate{}
	}
	return progressbar
}
