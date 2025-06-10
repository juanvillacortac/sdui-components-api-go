package labelicon

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

// You can define your meta properties here
type Meta struct {
	ID        string `json:"id"`
	LabelIcon struct {
		Icon struct {
			Meta struct {
				ForegroundColor string `json:"foregroundColor"`
				Gravity         string `json:"gravity"`
				Icon            string `json:"icon"`
			} `json:"meta"`
		} `json:"icon"`
		Label struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"label"`
	} `json:"labelIcon"`
	Type         string `json:"type"`
	PaddingLeft  *int   `json:"paddingLeft,omitempty"`
	PaddingRight *int   `json:"paddingRight,omitempty"`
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
