package checkbox

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type CheckboxTemplate struct {
	BottomSheet       map[string]any `json:"bottomSheet,omitempty"`
	CheckboxAlignment string         `json:"checkboxAlignment"`
	DefaultValue      bool           `json:"defaultValue"`
	ID                string         `json:"id"`
	IsEnabled         bool           `json:"isEnabled"`
	Required          bool           `json:"required"`
	SelectedValue     bool           `json:"selectedValue"`
	Title             struct {
		Meta struct {
			SecondaryText       []string `json:"secondaryText,omitempty"`
			SecondaryTextColor  string   `json:"secondaryTextColor"`
			SecondaryWeightFont string   `json:"secondaryWeightFont"`
			Text                string   `json:"text"`
			TextAlignment       string   `json:"textAlignment"`
			TextColor           string   `json:"textColor"`
			TextSize            int      `json:"textSize"`
			WeightFont          string   `json:"weightFont"`
		} `json:"meta"`
	} `json:"title"`
	TitleHelp *struct {
		Meta struct {
			Text          string `json:"text"`
			TextAlignment string `json:"textAlignment"`
			TextColor     string `json:"textColor"`
			TextSize      int    `json:"textSize"`
			WeightFont    string `json:"weightFont"`
		} `json:"meta"`
	} `json:"titleHelp,omitempty"`
	Type string `json:"type"`
}

func (checkbox CheckboxTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(checkbox)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewCheckboxTemplateFromMap(data map[string]any) CheckboxTemplate {
	var checkbox CheckboxTemplate
	if err := dynpages.UnmarshalMap(data, &checkbox); err != nil {
		return CheckboxTemplate{}
	}
	return checkbox
}
