package interactivecomponentscard

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func (template *InteractiveComponentsCardTemplate) applyComponentCardMetaValues(ctx context.Context, meta ComponentCard) {
	template.ComponentCard.IsCollapsed = meta.IsCollapsed
	template.ComponentCard.Title.Meta = meta.Title
	template.ComponentCard.ErrorTitle.Meta = meta.ErrorTitle
	template.ComponentCard.ErrorSubtitle.Meta = meta.ErrorSubtitle

	if meta.SubtitleCollapsed != nil {
		template.ComponentCard.SubtitleCollapsed = &metaTextTemplate{
			Meta: *meta.SubtitleCollapsed,
		}
	}
	if meta.SubtitleExpandable != nil {
		template.ComponentCard.SubtitleExpandable = &metaTextTemplate{
			Meta: *meta.SubtitleExpandable,
		}
	}
	if meta.HelpIcon != nil {
		template.ComponentCard.HelpIcon = &helpIconTemplate{
			SubtitleInfo: metaTextTemplate{
				Meta: meta.HelpIcon.SubtitleInfo,
			},
		}
	}
	components := []any{}
	for _, component := range meta.Components {
		helpers := dynpages.NewHandlerHelpers(ctx)
		rendered, err := helpers.RenderComponent(component.Component, component.Meta)
		if err != nil {
			return
		}
		components = append(components, rendered)
	}
	template.ComponentCard.Components = components
}

func (template *InteractiveComponentsCardTemplate) applyMetaValues(ctx context.Context, meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.Type != "" {
		template.Type = meta.Type
	}

	template.applyComponentCardMetaValues(ctx, meta.ComponentCard)
}
