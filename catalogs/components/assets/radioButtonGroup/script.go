package radiobuttongroup

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

var defaultOptionSize = 14

var defaultOptionValues = Option{
	Alignment:  "left",
	Color:      "#00C1D4",
	Size:       &defaultOptionSize,
	WeightFont: "regular",
}

type RawOptionType = struct {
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

type RawOptionMeta = struct {
	Text          string "json:\"text\""
	TextAlignment string "json:\"textAlignment\""
	TextColor     string "json:\"textColor\""
	TextSize      int    "json:\"textSize\""
	WeightFont    string "json:\"weightFont\""
}

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewRadioButtonGroupTemplateFromMap(req.Template)

	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.Value != "" {
		template.SelectedValue = &meta.Value
	}
	if meta.Title.Value != "" {
		template.Title.Meta.Text = meta.Title.Value
	}
	if meta.Title.Alignment != "" {
		template.Title.Meta.TextAlignment = meta.Title.Alignment
	}
	if meta.Title.Color != "" {
		template.Title.Meta.TextColor = meta.Title.Color
	}
	if meta.Title.Size != nil {
		template.Title.Meta.TextSize = *meta.Title.Size
	}
	if meta.Title.WeightFont != "" {
		template.Title.Meta.WeightFont = meta.Title.WeightFont
	}

	if meta.Required != nil {
		template.Required = *meta.Required
	}

	if meta.SelectedValue != "" {
		template.SelectedValue = &meta.SelectedValue
	}

	template.Options = make([]RawOptionType, 0)
	for _, o := range meta.Options {
		opt := defaultOptionValues
		opt.ID = o.ID
		opt.Value = o.Value
		if v := o.Alignment; v != "" {
			opt.Alignment = v
		}
		if v := o.Color; v != "" {
			opt.Color = v
		}
		if v := o.WeightFont; v != "" {
			opt.WeightFont = v
		}
		if v := o.Size; v != nil {
			opt.Size = v
		}
		template.Options = append(template.Options, RawOptionType{
			ID: opt.ID,
			Label: struct {
				Meta RawOptionMeta "json:\"meta\""
			}{
				Meta: RawOptionMeta{
					Text:          opt.Value,
					WeightFont:    opt.WeightFont,
					TextSize:      *opt.Size,
					TextColor:     opt.Color,
					TextAlignment: opt.Alignment,
				},
			},
		})
	}

	if meta.BottomSheet != nil {
		helpers := dynpages.NewHandlerHelpers(ctx)

		component, err := helpers.RenderComponent("bottomsheet", meta.BottomSheet)
		if err != nil {
			return template, err
		}
		if component != nil {
			m, _ := dynpages.ToMap(component)
			if bottomSheet, ok := m["bottomSheet"].(map[string]any); ok && bottomSheet != nil {
				template.BottomSheet = bottomSheet
			}
		}
	}

	return template, nil
}
