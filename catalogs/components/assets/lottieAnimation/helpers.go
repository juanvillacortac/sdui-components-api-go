package lottieAnimation

func (template *LottieAnimationTemplate) applyMetaValues(meta Meta) {

	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.Required != nil {
		template.Required = *meta.Required
	}
	if meta.LottieAnimation.AnimationURL != "" {
		template.LottieAnimation.Meta.AnimationURL = meta.LottieAnimation.AnimationURL
	}
	if meta.LottieAnimation.AnimationSpeed != nil {
		template.LottieAnimation.Meta.AnimationSpeed = *meta.LottieAnimation.AnimationSpeed
	}
	if meta.LottieAnimation.Height != nil {
		template.LottieAnimation.Meta.Height = *meta.LottieAnimation.Height
	}
	if meta.LottieAnimation.Width != nil {
		template.LottieAnimation.Meta.Width = *meta.LottieAnimation.Width
	}

	if meta.LottieAnimation.LoopMode != nil {
		template.LottieAnimation.Meta.LoopMode = *meta.LottieAnimation.LoopMode
	}
}
