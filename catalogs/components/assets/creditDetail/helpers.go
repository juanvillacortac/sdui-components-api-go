package creditdetail

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func (template *CreditDetailTemplate) applyMetaValues(ctx context.Context, meta Meta) {
	template.Required = meta.Required
	template.Checked = meta.Checked
	template.ShowRadioButton = meta.ShowRadioButton

	if meta.IdSummary != nil {
		template.IDSummary = *meta.IdSummary
	}

	if meta.ID != "" {
		template.ID = meta.ID
	}

	if meta.Type != "" {
		template.Type = meta.Type
	}

	/*COLLECTION*/

	if meta.Collection != nil {
		template.Collection = make([][]Collection, len(meta.Collection))
		for f, linecontent := range meta.Collection {
			dafaultTempleteCollection := Collection{
				Description: struct {
					Meta TemplateMetaText `json:"meta"`
				}{
					Meta: TemplateMetaText{
						Text:          "",
						TextColor:     "#003865",
						WeightFont:    "bold",
						TextAlignment: "center",
						TextSize:      16,
					},
				},
				Title: struct {
					Meta TemplateMetaText `json:"meta"`
				}{
					Meta: TemplateMetaText{
						Text:          "",
						TextColor:     "#373939",
						WeightFont:    "regular",
						TextAlignment: "center",
						TextSize:      16,
					},
				},
			}
			template.Collection[f] = make([]Collection, len(linecontent))
			for i, content := range linecontent {
				template.Collection[f][i] = dafaultTempleteCollection
				if content.Description != nil {
					/*DESCRIPTION*/
					if content.Description.Meta.Text != "" {
						template.Collection[f][i].Description.Meta.Text = content.Description.Meta.Text
					}
					if content.Description.Meta.TextColor != "" {
						template.Collection[f][i].Description.Meta.TextColor = content.Description.Meta.TextColor
					}
					if content.Description.Meta.WeightFont != "" {
						template.Collection[f][i].Description.Meta.WeightFont = content.Description.Meta.WeightFont
					}
					if content.Description.Meta.TextAlignment != "" {
						template.Collection[f][i].Description.Meta.TextAlignment = content.Description.Meta.TextAlignment
					}
					if content.Description.Meta.TextSize != nil {
						template.Collection[f][i].Description.Meta.TextSize = *content.Description.Meta.TextSize
					}

					/*TITLE*/
					if content.Title.Meta.Text != "" {
						template.Collection[f][i].Title.Meta.Text = content.Title.Meta.Text
					}
					if content.Title.Meta.TextColor != "" {
						template.Collection[f][i].Title.Meta.TextColor = content.Title.Meta.TextColor
					}
					if content.Title.Meta.WeightFont != "" {
						template.Collection[f][i].Title.Meta.WeightFont = content.Title.Meta.WeightFont
					}
					if content.Title.Meta.TextAlignment != "" {
						template.Collection[f][i].Title.Meta.TextAlignment = content.Title.Meta.TextAlignment
					}
					if content.Title.Meta.TextSize != nil {
						template.Collection[f][i].Title.Meta.TextSize = *content.Title.Meta.TextSize
					}
				}
			}
		}
	}

	/*HEADER*/
	if meta.Header.Amount != nil {
		if meta.Header.Amount.Meta.Text != "" {
			template.Header.Amount.Meta.Text = meta.Header.Amount.Meta.Text
		}
		if meta.Header.Amount.Meta.TextColor != "" {
			template.Header.Amount.Meta.TextColor = meta.Header.Amount.Meta.TextColor
		}
		if meta.Header.Amount.Meta.WeightFont != "" {
			template.Header.Amount.Meta.WeightFont = meta.Header.Amount.Meta.WeightFont
		}
		if meta.Header.Amount.Meta.TextAlignment != "" {
			template.Header.Amount.Meta.TextAlignment = meta.Header.Amount.Meta.TextAlignment
		}
		if meta.Header.Amount.Meta.TextSize != nil {
			template.Header.Amount.Meta.TextSize = *meta.Header.Amount.Meta.TextSize
		}
	}

	if meta.Header.Options != nil {
		if meta.Header.Options.Download != nil {
			template.Header.Options.Download.Action = meta.Header.Options.Download.Action
			template.Header.Options.Download.Icon = meta.Header.Options.Download.Icon
			if meta.Header.Options.Download.URL != nil {
				template.Header.Options.Download.URL = meta.Header.Options.Download.URL
			} else {
				template.Header.Options.Download.URL = nil
			}
		}

		if meta.Header.Options.Share != nil {
			template.Header.Options.Share.Action = meta.Header.Options.Share.Action
			template.Header.Options.Share.Icon = meta.Header.Options.Share.Icon

			if meta.Header.Options.Share.URL != nil {
				template.Header.Options.Share.URL = meta.Header.Options.Share.URL
			} else {
				template.Header.Options.Share.URL = nil
			}
		}
	}

	if meta.Header.Status != nil {
		if meta.Header.Status.Text != "" {
			template.Header.Status.Text = meta.Header.Status.Text
			template.Header.Status.Color = meta.Header.Status.Color
			template.Header.Status.DotColor = meta.Header.Status.DotColor
		}
	}

	if meta.Header.Title != nil {
		if meta.Header.Title.Meta.Text != "" {
			template.Header.Title.Meta.Text = meta.Header.Title.Meta.Text
			template.Header.Title.Meta.TextColor = meta.Header.Title.Meta.TextColor
			template.Header.Title.Meta.WeightFont = meta.Header.Title.Meta.WeightFont
			template.Header.Title.Meta.TextAlignment = meta.Header.Title.Meta.TextAlignment
			template.Header.Title.Meta.TextSize = meta.Header.Title.Meta.TextSize
		}
	}

	if meta.FlaggPreautorizado {
		labelIcons := []any{}
		for _, labels := range meta.LabelIconList {
			helpers := dynpages.NewHandlerHelpers(ctx)
			rendered, err := helpers.RenderComponent(labels.Component, labels.Meta)
			if err != nil {
				return
			}
			labelIcons = append(labelIcons, rendered)
		}
		template.LabelIconList = labelIcons
	}

	/* DESGLOSE DE GASTOS */
	template.Summary = make([]Summary, len(meta.Summary))
	for index, sum := range meta.Summary {
		sumary := Summary{}

		sumary.SummaryLine.Title.Meta.Text = sum.SummaryLine.Title.Meta.Text
		sumary.SummaryLine.Title.Meta.TextColor = sum.SummaryLine.Title.Meta.TextColor
		sumary.SummaryLine.Title.Meta.WeightFont = sum.SummaryLine.Title.Meta.WeightFont
		sumary.SummaryLine.Title.Meta.TextAlignment = sum.SummaryLine.Title.Meta.TextAlignment
		sumary.SummaryLine.Title.Meta.TextSize = sum.SummaryLine.Title.Meta.TextSize

		if sum.SummaryLine.Description != nil {
			sumary.SummaryLine.Description = &struct {
				Meta TemplateMetaText `json:"meta"`
			}{
				Meta: TemplateMetaText{
					Text:          sum.SummaryLine.Description.Meta.Text,
					TextColor:     sum.SummaryLine.Description.Meta.TextColor,
					WeightFont:    sum.SummaryLine.Description.Meta.WeightFont,
					TextAlignment: sum.SummaryLine.Description.Meta.TextAlignment,
					TextSize:      sum.SummaryLine.Description.Meta.TextSize,
				},
			}
		}

		if sum.SummaryLine.Separator != nil {
			sumary.SummaryLine.Separator = &struct {
				ForegroundColor string `json:"foregroundColor"`
				Height          int    `json:"height"`
			}{
				ForegroundColor: sum.SummaryLine.Separator.ForegroundColor,
				Height:          sum.SummaryLine.Separator.Height,
			}
		}

		if sum.SummaryLine.BottomSheet != nil {
			helpers := dynpages.NewHandlerHelpers(ctx)
			rendered, err := helpers.RenderComponent(sum.SummaryLine.BottomSheet.Component, sum.SummaryLine.BottomSheet.Meta)
			if err != nil {
				return
			}

			if renderedMap, ok := rendered.(map[string]any); ok {
				bottonSheet, ok := renderedMap["bottomSheet"].(map[string]any)
				if ok {
					sumary.SummaryLine.BottomSheet = &bottonSheet
				}
			}
		}
		template.Summary[index] = sumary
	}
}
