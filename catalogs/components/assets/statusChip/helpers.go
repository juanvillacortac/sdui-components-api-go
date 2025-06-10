package statusChip

func (template *StatusChipTemplate) applyMetaValues(meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.Status.Text != "" {
		template.Status.Text = meta.Status.Text
	}
	if meta.Status.Color != "" {
		template.Status.Color = meta.Status.Color
	}
	if meta.Status.DotColor != "" {
		template.Status.DotColor = meta.Status.DotColor
	}
}
