package accountselector

func (template *AccountSelectorTemplate) applyMetaValues(meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}

	if meta.Required {
		template.Required = meta.Required
	}

	template.applyTitleValues(meta.Title)
	template.applyAccountPickerValues(meta.AccountPicker)

}

func (template *AccountSelectorTemplate) applyTitleValues(meta TextMeta) {
	if meta.Text != "" {
		template.Title.Meta.Text = meta.Text
	}
	if meta.TextSize != 0 {
		template.Title.Meta.TextSize = meta.TextSize
	}
	if meta.WeightFont != "" {
		template.Title.Meta.WeightFont = meta.WeightFont
	}
	if meta.TextAlignment != "" {
		template.Title.Meta.TextAlignment = meta.TextAlignment
	}
	if meta.TextColor != "" {
		template.Title.Meta.TextColor = meta.TextColor
	}

}

func (template *AccountSelectorTemplate) applyAccountPickerValues(meta AccountPickerMeta) {
	if meta.ID != "" {
		template.AccountPicker.ID = meta.ID
	}
	template.applyAccountPickerTitleValues(meta.Title)
	template.applyAccountPickerSubTitleValues(meta.SubTitle)
	template.applyAccountPickerIcons(meta.LeftIcon, meta.RightIcon)
}

func (template *AccountSelectorTemplate) applyAccountPickerTitleValues(meta TextMeta) {
	if meta.Text != "" {
		template.AccountPicker.Title.Meta.Text = meta.Text
	}
	if meta.TextSize != 0 {
		template.AccountPicker.Title.Meta.TextSize = meta.TextSize
	}
	if meta.WeightFont != "" {
		template.AccountPicker.Title.Meta.WeightFont = meta.WeightFont
	}
	if meta.TextAlignment != "" {
		template.AccountPicker.Title.Meta.TextAlignment = meta.TextAlignment
	}
	if meta.TextColor != "" {
		template.AccountPicker.Title.Meta.TextColor = meta.TextColor
	}
}

func (template *AccountSelectorTemplate) applyAccountPickerSubTitleValues(meta TextMeta) {
	if meta.Text != "" {
		template.AccountPicker.SubTitle.Meta.Text = meta.Text
	}
	if meta.TextSize != 0 {
		template.AccountPicker.SubTitle.Meta.TextSize = meta.TextSize
	}
	if meta.WeightFont != "" {
		template.AccountPicker.SubTitle.Meta.WeightFont = meta.WeightFont
	}
	if meta.TextAlignment != "" {
		template.AccountPicker.SubTitle.Meta.TextAlignment = meta.TextAlignment
	}
	if meta.TextColor != "" {
		template.AccountPicker.SubTitle.Meta.TextColor = meta.TextColor
	}
}

func (template *AccountSelectorTemplate) applyAccountPickerIcons(metaLeft IconMeta, metaRight IconMeta) {
	template.AccountPicker.LeftIcon.Icon.ActiveIcon = metaLeft.ActiveIcon
	template.AccountPicker.LeftIcon.Icon.ActiveTintColor = metaLeft.ActiveTintColor
	template.AccountPicker.LeftIcon.Icon.DefaultIcon = metaLeft.DefaultIcon
	template.AccountPicker.LeftIcon.Icon.DefaultTintColor = metaLeft.DefaultTintColor
	template.AccountPicker.LeftIcon.Icon.InactiveIcon = metaLeft.InactiveIcon
	template.AccountPicker.LeftIcon.Icon.InactiveTintColor = metaLeft.InactiveTintColor

	template.AccountPicker.RightIcon.Icon.ActiveIcon = metaRight.ActiveIcon
	template.AccountPicker.RightIcon.Icon.ActiveTintColor = metaRight.ActiveTintColor
	template.AccountPicker.RightIcon.Icon.DefaultIcon = metaRight.DefaultIcon
	template.AccountPicker.RightIcon.Icon.DefaultTintColor = metaRight.DefaultTintColor
	template.AccountPicker.RightIcon.Icon.InactiveIcon = metaRight.InactiveIcon
	template.AccountPicker.RightIcon.Icon.InactiveTintColor = metaRight.InactiveTintColor
}
