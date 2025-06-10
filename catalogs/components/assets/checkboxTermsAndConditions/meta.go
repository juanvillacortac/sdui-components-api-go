package checkboxtermsandconditions

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type TitleWithLinkMeta struct {
	LinkColor     *string `json:"linkColor"`
	LinkText      string  `json:"linkText"`
	Text          string  `json:"text"`
	TextAlignment string  `json:"textAlignment"`
	TextColor     string  `json:"textColor"`
	TextSize      int     `json:"textSize"`
	URL           string  `json:"url"`
	WeightFont    string  `json:"weightFont"`
}

type Meta struct {
	BottomSheet struct {
		ReplaceContent bool `json:"replaceContent"`
		Content        []struct {
			Description *struct {
				Meta struct {
					Text          string `json:"text"`
					TextAlignment string `json:"textAlignment"`
					TextColor     string `json:"textColor"`
					TextSize      int    `json:"textSize"`
					WeightFont    string `json:"weightFont"`
				} `json:"meta"`
			} `json:"description,omitempty"`
			Title *struct {
				Meta struct {
					Text          string `json:"text"`
					TextAlignment string `json:"textAlignment"`
					TextColor     string `json:"textColor"`
					TextSize      int    `json:"textSize"`
					Underline     bool   `json:"underline,omitempty"`
					URL           string `json:"url,omitempty"`
					WeightFont    string `json:"weightFont"`
				} `json:"meta"`
			} `json:"title,omitempty"`
		} `json:"content"`
		Title struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"title"`
	} `json:"bottomSheet"`
	DefaultValue  bool   `json:"defaultValue"`
	ID            string `json:"id"`
	IsEnabled     bool   `json:"isEnabled"`
	Required      bool   `json:"required"`
	SelectedValue bool   `json:"selectedValue"`
	TitleWithLink struct {
		Meta struct {
			LinkColor     *string `json:"linkColor,omitempty"`
			LinkText      string  `json:"linkText"`
			Text          string  `json:"text"`
			TextAlignment string  `json:"textAlignment"`
			TextColor     string  `json:"textColor"`
			TextSize      int     `json:"textSize"`
			URL           string  `json:"url"`
			WeightFont    string  `json:"weightFont"`
		} `json:"meta"`
	} `json:"titleWithLink"`
	Type string `json:"type"`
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
