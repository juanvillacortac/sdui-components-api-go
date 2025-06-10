package labellistcard

func (template *LabelListCardTemplate) applyMetaValues(meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}

	if meta.ComponentCard.IsCollapsed != nil {
		template.ComponentCard.IsCollapsed = *meta.ComponentCard.IsCollapsed
	}

	if meta.ComponentCard.Title.Text != "" {
		template.ComponentCard.Title.Meta.Text = meta.ComponentCard.Title.Text
	}

	if meta.ComponentCard.Title.TextSize != nil {
		template.ComponentCard.Title.Meta.TextSize = *meta.ComponentCard.Title.TextSize
	}

	if meta.ComponentCard.Title.WeightFont != "" {
		template.ComponentCard.Title.Meta.WeightFont = meta.ComponentCard.Title.WeightFont
	}

	if meta.ComponentCard.Title.TextColor != "" {
		template.ComponentCard.Title.Meta.TextColor = meta.ComponentCard.Title.TextColor
	}

	if meta.ComponentCard.Title.TextAlignment != "" {
		template.ComponentCard.Title.Meta.TextAlignment = meta.ComponentCard.Title.TextAlignment
	}

	if meta.ComponentCard.SubtitleCollapsed.Text != "" {
		template.ComponentCard.SubtitleCollapsed.Meta.Text = meta.ComponentCard.SubtitleCollapsed.Text
	}

	if meta.ComponentCard.SubtitleCollapsed.TextSize != nil {
		template.ComponentCard.SubtitleCollapsed.Meta.TextSize = *meta.ComponentCard.SubtitleCollapsed.TextSize
	}

	if meta.ComponentCard.SubtitleCollapsed.WeightFont != "" {
		template.ComponentCard.SubtitleCollapsed.Meta.WeightFont = meta.ComponentCard.SubtitleCollapsed.WeightFont
	}

	if meta.ComponentCard.SubtitleCollapsed.TextColor != "" {
		template.ComponentCard.SubtitleCollapsed.Meta.TextColor = meta.ComponentCard.SubtitleCollapsed.TextColor
	}

	if meta.ComponentCard.SubtitleCollapsed.TextAlignment != "" {
		template.ComponentCard.SubtitleCollapsed.Meta.TextAlignment = meta.ComponentCard.SubtitleCollapsed.TextAlignment
	}

	if meta.ComponentCard.SubtitleExpandable.Text != "" {
		template.ComponentCard.SubtitleExpandable.Meta.Text = meta.ComponentCard.SubtitleExpandable.Text
	}

	if meta.ComponentCard.SubtitleExpandable.TextSize != nil {
		template.ComponentCard.SubtitleExpandable.Meta.TextSize = *meta.ComponentCard.SubtitleExpandable.TextSize
	}

	if meta.ComponentCard.SubtitleExpandable.WeightFont != "" {
		template.ComponentCard.SubtitleExpandable.Meta.WeightFont = meta.ComponentCard.SubtitleExpandable.WeightFont
	}

	if meta.ComponentCard.SubtitleExpandable.TextColor != "" {
		template.ComponentCard.SubtitleExpandable.Meta.TextColor = meta.ComponentCard.SubtitleExpandable.TextColor
	}

	if meta.ComponentCard.SubtitleExpandable.TextAlignment != "" {
		template.ComponentCard.SubtitleExpandable.Meta.TextAlignment = meta.ComponentCard.SubtitleExpandable.TextAlignment
	}

	if meta.ComponentCard.Icon != "" {
		template.Icon = &struct {
			Meta struct {
				Icon string `json:"icon"`
			} `json:"meta"`
		}{
			Meta: struct {
				Icon string `json:"icon"`
			}{Icon: meta.ComponentCard.Icon},
		}
	}
}
