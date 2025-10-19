package interactiveselfiecard

func (template *InteractiveSelfieCardTemplate) applyTitleMetaValues(meta TextMeta) {
	if meta.Value != "" {
		template.ExpandableCard.Title.Meta.Text = meta.Value
	}
	if meta.Size != nil {
		template.ExpandableCard.Title.Meta.TextSize = *meta.Size
	}
	if meta.Color != "" {
		template.ExpandableCard.Title.Meta.TextColor = meta.Color
	}
	if meta.WeightFont != "" {
		template.ExpandableCard.Title.Meta.WeightFont = meta.WeightFont
	}
}

func (template *InteractiveSelfieCardTemplate) applySubtitleCollapsedMetaValues(meta TextMeta) {
	if meta.Value != "" {
		template.ExpandableCard.SubtitleCollapsed.Meta.Text = meta.Value
	}
	if meta.Size != nil {
		template.ExpandableCard.SubtitleCollapsed.Meta.TextSize = *meta.Size
	}
	if meta.Color != "" {
		template.ExpandableCard.SubtitleCollapsed.Meta.TextColor = meta.Color
	}
	if meta.WeightFont != "" {
		template.ExpandableCard.SubtitleCollapsed.Meta.WeightFont = meta.WeightFont
	}
}

func (template *InteractiveSelfieCardTemplate) applySubtitleExpandableMetaValues(meta TextMeta) {
	if meta.Value != "" {
		template.ExpandableCard.SubtitleExpandable.Meta.Text = meta.Value
	}
	if meta.Size != nil {
		template.ExpandableCard.SubtitleExpandable.Meta.TextSize = *meta.Size
	}
	if meta.Color != "" {
		template.ExpandableCard.SubtitleExpandable.Meta.TextColor = meta.Color
	}
	if meta.WeightFont != "" {
		template.ExpandableCard.SubtitleExpandable.Meta.WeightFont = meta.WeightFont
	}
}

func (template *InteractiveSelfieCardTemplate) applyDescriptionMetaValues(meta TextMeta) {
	if meta.Value != "" {
		template.ExpandableCard.Description.Meta.Text = meta.Value
	}
	if meta.Size != nil {
		template.ExpandableCard.Description.Meta.TextSize = *meta.Size
	}
	if meta.Color != "" {
		template.ExpandableCard.Description.Meta.TextColor = meta.Color
	}
	if meta.WeightFont != "" {
		template.ExpandableCard.Description.Meta.WeightFont = meta.WeightFont
	}
	if meta.Alignment != "" {
		template.ExpandableCard.Description.Meta.TextAlignment = meta.Alignment
	}
}

func (template *InteractiveSelfieCardTemplate) applyMetaValues(meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	template.ExpandableCard.Preview.Value = meta.Value
	if meta.Required != nil {
		template.Required = *meta.Required
	}

	if meta.ShouldRecordVideo != nil {
		template.ShouldRecordVideo = meta.ShouldRecordVideo
	}

	if meta.IsEnable != nil {
		template.IsEnable = *meta.IsEnable
	}

	template.applyTitleMetaValues(meta.Title)
	template.applyDescriptionMetaValues(meta.Title)
	template.applySubtitleCollapsedMetaValues(meta.SubtitleCollapsed)
	template.applySubtitleExpandableMetaValues(meta.SubtitleExpandable)
}
