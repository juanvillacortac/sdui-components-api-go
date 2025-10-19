package imagecontainer

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/api"

func (template *ImageContainerTemplate) applyMetaValues(generalParams api.GeneralParams, meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}

	if meta.Required != nil {
		template.Required = *meta.Required
	}

	if meta.Image.ScaleType != "" {
		template.Image.Meta.ScaleType = meta.Image.ScaleType
	} else if generalParams.Platform == api.PlatformWeb {
		template.Image.Meta.ScaleType = "crop"
	}

	if meta.Image.Icon != "" {
		template.Image.Meta.Icon = meta.Image.Icon
	}

	if meta.Image.Width != 0 {
		template.Image.Meta.Width = meta.Image.Width
	}

	if meta.Image.Height != 0 {
		template.Image.Meta.Height = meta.Image.Height
	}

	if meta.Image.Alignment != "" {
		template.Image.Meta.Alignment = meta.Image.Alignment
	}
}
