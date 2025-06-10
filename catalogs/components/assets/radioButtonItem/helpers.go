package radiobuttonitem

func (template *RadioButtonItemTemplate) applyTitleMetaValues(meta Meta) {
	if meta.Title.Text != "" {
		template.Title.Meta.Text = meta.Title.Text
	}
	if meta.Title.TextSize != nil {
		template.Title.Meta.TextSize = *meta.Title.TextSize
	}
	if meta.Title.WeightFont != "" {
		template.Title.Meta.WeightFont = meta.Title.WeightFont
	}
	if meta.Title.TextColor != "" {
		template.Title.Meta.TextColor = meta.Title.TextColor
	}
	if meta.Title.TextAlignment != "" {
		template.Title.Meta.TextAlignment = meta.Title.TextAlignment
	}
}

func (template *RadioButtonItemTemplate) applySubTitleMetaValues(meta Meta) {
	if meta.SubTitle.Text == "" {
		return
	}

	template.Subtitle = &SubTitleTemplate{}
	if meta.SubTitle.Text != "" {
		template.Subtitle.Meta.Text = meta.SubTitle.Text
	}
	if meta.SubTitle.TextSize != nil {
		template.Subtitle.Meta.TextSize = *meta.SubTitle.TextSize
	}
	if meta.SubTitle.WeightFont != "" {
		template.Subtitle.Meta.WeightFont = meta.SubTitle.WeightFont
	}
	if meta.SubTitle.TextColor != "" {
		template.Subtitle.Meta.TextColor = meta.SubTitle.TextColor
	}
	if meta.SubTitle.TextAlignment != "" {
		template.Subtitle.Meta.TextAlignment = meta.SubTitle.TextAlignment
	}
}

func (template *RadioButtonItemTemplate) applyMetaValues(meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}

	template.Checked = meta.Checked
	template.applyTitleMetaValues(meta)
	template.applySubTitleMetaValues(meta)
}
