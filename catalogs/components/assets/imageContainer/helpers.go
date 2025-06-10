package imagecontainer

func (template *ImageContainerTemplate) applyMetaValues(meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}

	if meta.Required != nil {
		template.Required = *meta.Required
	}

	if meta.Image.ScaleType != "" {
		template.Image.Meta.ScaleType = meta.Image.ScaleType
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
		template.Image.Meta.Alignment = &meta.Image.Alignment
	}
}
