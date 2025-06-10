package imagecontainer

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type ImageContainerTemplate struct {
	ID    string `json:"id"`
	Image struct {
		Meta struct {
			Alignment *string `json:"alignment,omitempty"`
			Height    int     `json:"height"`
			Icon      string  `json:"icon"`
			ScaleType string  `json:"scaleType"`
			Width     int     `json:"width"`
		} `json:"meta"`
	} `json:"image"`
	Required bool   `json:"required"`
	Type     string `json:"type"`
}

func (imagecontainer ImageContainerTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(imagecontainer)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewImageContainerTemplateFromMap(data map[string]any) ImageContainerTemplate {
	var imagecontainer ImageContainerTemplate
	if err := dynpages.UnmarshalMap(data, &imagecontainer); err != nil {
		return ImageContainerTemplate{}
	}
	return imagecontainer
}
