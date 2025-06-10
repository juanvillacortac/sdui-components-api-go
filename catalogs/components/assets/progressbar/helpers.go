package progressbar

func (template *ProgressbarTemplate) applyMetaValues(meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.BarBackgroundColor != "" {
		template.Progressbar.Meta.BarBackgroundColor = meta.BarBackgroundColor
	}
	if meta.BarColor != "" {
		template.Progressbar.Meta.BarColor = meta.BarColor
	}
	if meta.Step > 0 {
		template.Progressbar.Meta.Step = meta.Step
	}
	if meta.TotalSteps > 0 {
		template.Progressbar.Meta.TotalSteps = meta.TotalSteps
	}
	if meta.Text != "" {
		template.Progressbar.Title.Meta.Text = meta.Text
	}
	if meta.TextAlignment != "" {
		template.Progressbar.Title.Meta.TextAlignment = meta.TextAlignment
	}
	if meta.TextColor != "" {
		template.Progressbar.Title.Meta.TextColor = meta.TextColor
	}
	if meta.TextSize > 0 {
		template.Progressbar.Title.Meta.TextSize = meta.TextSize
	}
	if meta.WeightFont != "" {
		template.Progressbar.Title.Meta.WeightFont = meta.WeightFont
	}

	template.Required = meta.Required
}
