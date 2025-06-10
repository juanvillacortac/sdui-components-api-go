package interactivetextfieldscard

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type TextTemplateValues = struct {
	Text       string `json:"text"`
	TextColor  string `json:"textColor"`
	TextSize   int    `json:"textSize"`
	WeightFont string `json:"weightFont"`
}

func applyTextValues(meta TextMeta, data *TextTemplateValues) {
	if meta.Value != "" {
		data.Text = meta.Value
	}
	if meta.WeightFont != "" {
		data.WeightFont = meta.WeightFont
	}
	if meta.Size != nil {
		data.TextSize = *meta.Size
	}
	if meta.Color != "" {
		data.TextColor = meta.Color
	}
}

func (template *InteractiveTextFieldsCardTemplate) ApplyTextFields(ctx context.Context, meta Meta) error {
	helpers := dynpages.NewHandlerHelpers(ctx)
	for _, meta := range meta.TextFields {
		rendered, err := helpers.RenderComponent("interactiveTextField", meta)
		if err != nil {
			return err
		}
		template.ExpandableCard.OptionsEditText = append(template.ExpandableCard.OptionsEditText, map[string]any{
			"interactiveTextField": rendered,
		})
	}
	return nil
}

func (template *InteractiveTextFieldsCardTemplate) ApplyMeta(ctx context.Context, meta Meta) error {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	applyTextValues(meta.Title, &template.ExpandableCard.Title.Meta)
	applyTextValues(meta.SuccessTitle, &template.ExpandableCard.SuccessTitle.Meta)
	applyTextValues(meta.ErrorTitle, &template.ExpandableCard.ErrorTitle.Meta)
	applyTextValues(meta.SubtitleExpandable, &template.ExpandableCard.SubtitleExpandable.Meta)
	applyTextValues(meta.SubtitleCollapsed, &template.ExpandableCard.SubtitleCollapsed.Meta)
	applyTextValues(meta.ErrorSubtitle, &template.ExpandableCard.ErrorSubtitle.Meta)
	applyTextValues(meta.SuccessSubtitle, &template.ExpandableCard.SuccessSubtitle.Meta)
	if meta.Help == nil {
		template.ExpandableCard.HelpIcon = nil
	} else {
		applyTextValues(*meta.Help, &template.ExpandableCard.HelpIcon.SubtitleInfo.Meta)
	}

	if meta.Icon != "" {
		template.Icon = &struct {
			Meta struct {
				Icon string "json:\"icon\""
			} "json:\"meta\""
		}{
			Meta: struct {
				Icon string "json:\"icon\""
			}{
				Icon: meta.Icon,
			},
		}
	}

	return template.ApplyTextFields(ctx, meta)
}
