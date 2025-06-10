package brandselectioncards

func (template *BrandSelectionCardsTemplate) applyMetaValues(meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}

	if meta.Required != nil {
		template.Required = *meta.Required
	}
}
