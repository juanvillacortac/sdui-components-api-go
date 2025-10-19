package imagecontainer

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type ImageContainerTemplateImage = struct {
	Meta ImageContainerTemplateImageMeta `json:"meta" yaml:"meta"`
}

type ImageContainerTemplateImageMeta = struct {
	Alignment string `json:"alignment" yaml:"alignment"`
	Height    int    `json:"height" yaml:"height"`
	Icon      string `json:"icon" yaml:"icon"`
	ScaleType string `json:"scaleType" yaml:"scaleType"`
	Width     int    `json:"width" yaml:"width"`
}

type ImageContainerTemplate struct {
	ID       string                      `json:"id" yaml:"id"`
	Image    ImageContainerTemplateImage `json:"image" yaml:"image"`
	Required bool                        `json:"required" yaml:"required"`
	Type     string                      `json:"type" yaml:"type"`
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
