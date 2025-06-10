package bottomsheetv2

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type contentTemplate struct {
	Description any `json:"description,omitempty"`
	Title       any `json:"title,omitempty"`
}

type BottomsheetV2Template struct {
	BottomSheet struct {
		Content    []contentTemplate `json:"content,omitempty"`
		IconAction struct {
			Meta struct {
				Icon string `json:"icon"`
			} `json:"meta"`
		} `json:"iconAction"`
		Title       any `json:"title"`
		TitleAction any `json:"titleAction,omitempty"`
	} `json:"bottomSheet"`
	ID   string `json:"id"`
	Type string `json:"type"`
}

func (bottomsheetv2 BottomsheetV2Template) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(bottomsheetv2)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewBottomsheetV2TemplateFromMap(data map[string]any) BottomsheetV2Template {
	var bottomsheetv2 BottomsheetV2Template
	if err := dynpages.UnmarshalMap(data, &bottomsheetv2); err != nil {
		return BottomsheetV2Template{}
	}
	return bottomsheetv2
}
