package label

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type LabelTemplateLabel = struct {
	Meta         LabelTemplateLabelMeta `json:"meta" yaml:"meta"`
	PaddingLeft  *int                   `json:"paddingLeft,omitempty" yaml:"paddingLeft,omitempty"`
	PaddingRight *int                   `json:"paddingRight,omitempty" yaml:"paddingRight,omitempty"`
}

type LabelTemplateLabelMeta = struct {
	SecondaryText       *string `json:"secondaryText,omitempty" yaml:"secondaryText,omitempty"`
	SecondaryTextColor  *string `json:"secondaryTextColor,omitempty" yaml:"secondaryTextColor,omitempty"`
	SecondaryWeightFont *string `json:"secondaryWeightFont,omitempty" yaml:"secondaryWeightFont,omitempty"`
	Text                string  `json:"text" yaml:"text"`
	TextAlignment       string  `json:"textAlignment" yaml:"textAlignment"`
	TextColor           string  `json:"textColor" yaml:"textColor"`
	TextSize            int     `json:"textSize" yaml:"textSize"`
	WeightFont          string  `json:"weightFont" yaml:"weightFont"`
}

type LabelTemplate struct {
	ID       string             `json:"id" yaml:"id"`
	Label    LabelTemplateLabel `json:"label" yaml:"label"`
	Required bool               `json:"required" yaml:"required"`
	Type     string             `json:"type" yaml:"type"`
}

func (label LabelTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(label)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewLabelTemplateFromMap(data map[string]any) LabelTemplate {
	var label LabelTemplate
	if err := dynpages.UnmarshalMap(data, &label); err != nil {
		return LabelTemplate{}
	}
	return label
}
