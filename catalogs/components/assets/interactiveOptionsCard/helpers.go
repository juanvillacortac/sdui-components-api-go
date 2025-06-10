package interactiveoptionscard

import (
	"context"
)

var defaultOptionSize = 14

var defaultOptionValues = Options{
	Label: TextMeta{
		TextAlignment: "left",
		TextColor:     "#00C1D4",
		TextSize:      &defaultOptionSize,
		WeightFont:    "regular",
	},
}

type OptionType = struct {
	ID    string "json:\"id\""
	Label struct {
		Meta struct {
			Text          string "json:\"text\""
			TextAlignment string "json:\"textAlignment\""
			TextColor     string "json:\"textColor\""
			TextSize      int    "json:\"textSize\""
			WeightFont    string "json:\"weightFont\""
		} "json:\"meta\""
	} "json:\"label\""
}

type OptionMeta = struct {
	Text          string "json:\"text\""
	TextAlignment string "json:\"textAlignment\""
	TextColor     string "json:\"textColor\""
	TextSize      int    "json:\"textSize\""
	WeightFont    string "json:\"weightFont\""
}

func (template *InteractiveOptionsCardTemplate) applyLeftIconMetaValues(meta IconMeta) {
	if meta.DefaultTintColor != "" {
		template.ExpandableCard.LeftIcon.Icon.DefaultTintColor = meta.DefaultTintColor
	}
	if meta.InactiveTintColor != "" {
		template.ExpandableCard.LeftIcon.Icon.InactiveTintColor = meta.InactiveTintColor
	}
	if meta.ActiveTintColor != "" {
		template.ExpandableCard.LeftIcon.Icon.ActiveTintColor = meta.ActiveTintColor
	}
	if meta.DefaultIcon != "" {
		template.ExpandableCard.LeftIcon.Icon.DefaultIcon = meta.DefaultIcon
	}
	if meta.InactiveIcon != "" {
		template.ExpandableCard.LeftIcon.Icon.InactiveIcon = meta.InactiveIcon
	}
	if meta.ActiveIcon != "" {
		template.ExpandableCard.LeftIcon.Icon.ActiveIcon = &meta.ActiveIcon
	}
}

func (template *InteractiveOptionsCardTemplate) applyRightIconMetaValues(meta IconMeta) {
	if meta.DefaultTintColor != "" {
		template.ExpandableCard.RightIcon.Icon.DefaultTintColor = meta.DefaultTintColor
	}
	if meta.InactiveTintColor != "" {
		template.ExpandableCard.RightIcon.Icon.InactiveTintColor = meta.InactiveTintColor
	}
	if meta.ActiveTintColor != "" {
		template.ExpandableCard.RightIcon.Icon.ActiveTintColor = meta.ActiveTintColor
	}
	if meta.DefaultIcon != "" {
		template.ExpandableCard.RightIcon.Icon.DefaultIcon = meta.DefaultIcon
	}
	if meta.InactiveIcon != "" {
		template.ExpandableCard.RightIcon.Icon.InactiveIcon = meta.InactiveIcon
	}
	if meta.ActiveIcon != "" {
		template.ExpandableCard.RightIcon.Icon.ActiveIcon = &meta.ActiveIcon
	}
}

func (template *InteractiveOptionsCardTemplate) applyMetaValues(ctx context.Context, meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}

	template.IsEnabled = meta.IsEnabled

	if meta.ExpandableCard.Title != nil {
		template.ExpandableCard.Title = &metaTextTemplate{
			Meta: *meta.ExpandableCard.Title,
		}
	}

	if meta.ExpandableCard.OptionsTitle != nil {
		template.ExpandableCard.OptionsTitle = &metaTextTemplate{
			Meta: *meta.ExpandableCard.OptionsTitle,
		}
	}

	if meta.ExpandableCard.Description != nil {
		template.ExpandableCard.Description = &metaTextTemplate{
			Meta: *meta.ExpandableCard.Description,
		}
	}

	if meta.ExpandableCard.HelpIcon.SubtitleInfo != nil {
		template.ExpandableCard.HelpIcon.SubtitleInfo = &metaTextTemplate{
			Meta: *meta.ExpandableCard.HelpIcon.SubtitleInfo,
		}
	}

	if meta.ExpandableCard.SubtitleCollapsed != nil {
		template.ExpandableCard.SubtitleCollapsed = &metaTextTemplate{
			Meta: *meta.ExpandableCard.SubtitleCollapsed,
		}
	}

	if meta.ExpandableCard.SubtitleExpandable != nil {
		template.ExpandableCard.SubtitleExpandable = &metaTextTemplate{
			Meta: *meta.ExpandableCard.SubtitleExpandable,
		}
	}

	if meta.ExpandableCard.SuccessSubtitle != nil {
		template.ExpandableCard.SuccessSubtitle = &metaTextTemplate{
			Meta: *meta.ExpandableCard.SuccessSubtitle,
		}
	}

	if meta.ExpandableCard.SuccessTitle != nil {
		template.ExpandableCard.SuccessTitle = &metaTextTemplate{
			Meta: *meta.ExpandableCard.SuccessTitle,
		}
	}

	template.ExpandableCard.Options = make([]OptionType, 0)
	for _, o := range meta.ExpandableCard.Options {
		opt := defaultOptionValues
		opt.ID = o.ID
		if v := o.Label.Text; v != "" {
			opt.Label.Text = v
		}
		if v := o.Label.TextAlignment; v != "" {
			opt.Label.TextAlignment = v
		}
		if v := o.Label.TextColor; v != "" {
			opt.Label.TextColor = v
		}
		if v := o.Label.WeightFont; v != "" {
			opt.Label.WeightFont = v
		}
		if v := o.Label.TextSize; v != nil {
			opt.Label.TextSize = v
		}
		template.ExpandableCard.Options = append(template.ExpandableCard.Options, OptionType{
			ID: opt.ID,
			Label: struct {
				Meta OptionMeta "json:\"meta\""
			}{
				Meta: OptionMeta{
					Text:          opt.Label.Text,
					WeightFont:    opt.Label.WeightFont,
					TextSize:      *opt.Label.TextSize,
					TextColor:     opt.Label.TextColor,
					TextAlignment: opt.Label.TextAlignment,
				},
			},
		})
	}

	template.applyLeftIconMetaValues(meta.ExpandableCard.LeftIcon)
	template.applyRightIconMetaValues(meta.ExpandableCard.RightIcon)
}
