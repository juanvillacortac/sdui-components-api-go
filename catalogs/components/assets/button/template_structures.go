package button

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type ButtonTemplate struct {
	Action *struct {
		Destination *string `json:"destination,omitempty"`
		Endpoint    *string `json:"endpoint,omitempty"`
		Message     *string `json:"message,omitempty"`
		Title       *string `json:"title,omitempty"`
		Type        string  `json:"type"`
	} `json:"action,omitempty"`
	AlwaysActive           bool    `json:"alwaysActive"`
	BorderColor            *string `json:"borderColor,omitempty"`
	DisableBackgroundColor string  `json:"disableBackgroundColor"`
	EnableBackgroundColor  string  `json:"enableBackgroundColor"`
	ID                     string  `json:"id"`
	Title                  struct {
		Meta struct {
			Text          string `json:"text"`
			TextAlignment string `json:"textAlignment"`
			TextColor     string `json:"textColor"`
			TextSize      int    `json:"textSize"`
			WeightFont    string `json:"weightFont"`
		} `json:"meta"`
	} `json:"title"`
	Type string `json:"type"`
}

func (button ButtonTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(button)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewButtonTemplateFromMap(data map[string]any) ButtonTemplate {
	var button ButtonTemplate
	if err := dynpages.UnmarshalMap(data, &button); err != nil {
		return ButtonTemplate{}
	}
	return button
}
