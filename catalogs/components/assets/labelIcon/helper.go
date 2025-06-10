package labelicon

func (template *LabelIconTemplate) applyMetaValues(meta Meta) {
	// ID
	if meta.ID != "" {
		template.ID = meta.ID
	}

	// LabelIcon Icon Meta
	if meta.LabelIcon.Icon.Meta.ForegroundColor != "" {
		template.LabelIcon.Icon.Meta.ForegroundColor = meta.LabelIcon.Icon.Meta.ForegroundColor
	}
	if meta.LabelIcon.Icon.Meta.Gravity != "" {
		template.LabelIcon.Icon.Meta.Gravity = meta.LabelIcon.Icon.Meta.Gravity
	}
	if meta.LabelIcon.Icon.Meta.Icon != "" {
		template.LabelIcon.Icon.Meta.Icon = meta.LabelIcon.Icon.Meta.Icon
	}

	// LabelIcon Label Meta
	if meta.LabelIcon.Label.Meta.Text != "" {
		template.LabelIcon.Label.Meta.Text = meta.LabelIcon.Label.Meta.Text
	}
	if meta.LabelIcon.Label.Meta.TextAlignment != "" {
		template.LabelIcon.Label.Meta.TextAlignment = meta.LabelIcon.Label.Meta.TextAlignment
	}
	if meta.LabelIcon.Label.Meta.TextColor != "" {
		template.LabelIcon.Label.Meta.TextColor = meta.LabelIcon.Label.Meta.TextColor
	}
	if meta.LabelIcon.Label.Meta.TextSize != 0 {
		template.LabelIcon.Label.Meta.TextSize = meta.LabelIcon.Label.Meta.TextSize
	}
	if meta.LabelIcon.Label.Meta.WeightFont != "" {
		template.LabelIcon.Label.Meta.WeightFont = meta.LabelIcon.Label.Meta.WeightFont
	}
	if meta.PaddingLeft != nil {
		template.LabelIcon.PaddingLeft = *meta.PaddingLeft
	}
	if meta.PaddingRight != nil {
		template.LabelIcon.PaddingRight = *meta.PaddingRight
	}
	// Type
	if meta.Type != "" {
		template.Type = meta.Type
	}
}
