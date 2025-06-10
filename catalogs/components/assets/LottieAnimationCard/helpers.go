package lottieanimationcard

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func (template *LottieAnimationCardTemplate) applyMetaValues(ctx context.Context, meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	template.LottieAnimationCard.Meta = meta.LottieAnimationCard.Meta

	helpers := dynpages.NewHandlerHelpers(ctx)
	rendered, err := helpers.RenderComponent("BottomSheetLabelList", meta.LottieAnimationCard.Content)
	if err != nil {
		return
	}
	template.LottieAnimationCard.Content = rendered.(map[string]any)

}
