package labeliconcard

func (template *labelIconCardTemplate) applyMetaValues(meta Meta) {
	// ID
	if meta.ID != "" {
		template.ID = meta.ID
	}

	// Type
	if meta.Type != "" {
		template.Type = meta.Type
	}

	if meta.ComponentCard.Title != nil {
		template.ComponentCard.Title = &metaTextTemplate{
			Meta: *meta.ComponentCard.Title,
		}
	}

	if meta.ComponentCard.SubtitleExpandable != nil {
		template.ComponentCard.SubtitleExpandable = &metaTextTemplate{
			Meta: *meta.ComponentCard.SubtitleExpandable,
		}
	}

	for i, meta := range meta.ComponentCard.LabelIconList {

		template.ComponentCard.LabelIconList[i].Id = meta.Id
		template.ComponentCard.LabelIconList[i].Type = meta.Type

		// Icon Meta
		if meta.LabelIcon.Icon.Meta.ForegroundColor != "" {
			template.ComponentCard.LabelIconList[i].LabelIcon.Icon.Meta.ForegroundColor = meta.LabelIcon.Icon.Meta.ForegroundColor
		}
		if meta.LabelIcon.Icon.Meta.Gravity != "" {
			template.ComponentCard.LabelIconList[i].LabelIcon.Icon.Meta.Gravity = meta.LabelIcon.Icon.Meta.Gravity
		}
		if meta.LabelIcon.Icon.Meta.Icon != "" {
			template.ComponentCard.LabelIconList[i].LabelIcon.Icon.Meta.Icon = meta.LabelIcon.Icon.Meta.Icon
		}

		// Label Meta
		if meta.LabelIcon.Label.Meta.Text != "" {
			template.ComponentCard.LabelIconList[i].LabelIcon.Label.Meta.Text = meta.LabelIcon.Label.Meta.Text
		}
		if meta.LabelIcon.Label.Meta.TextAlignment != "" {
			template.ComponentCard.LabelIconList[i].LabelIcon.Label.Meta.TextAlignment = meta.LabelIcon.Label.Meta.TextAlignment
		}
		if meta.LabelIcon.Label.Meta.TextColor != "" {
			template.ComponentCard.LabelIconList[i].LabelIcon.Label.Meta.TextColor = meta.LabelIcon.Label.Meta.TextColor
		}
		if meta.LabelIcon.Label.Meta.TextSize != 0 {
			template.ComponentCard.LabelIconList[i].LabelIcon.Label.Meta.TextSize = meta.LabelIcon.Label.Meta.TextSize
		}
		if meta.LabelIcon.Label.Meta.WeightFont != "" {
			template.ComponentCard.LabelIconList[i].LabelIcon.Label.Meta.WeightFont = meta.LabelIcon.Label.Meta.WeightFont
		}
	}
}
