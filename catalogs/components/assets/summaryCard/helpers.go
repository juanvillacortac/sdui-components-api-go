package summarycard

func (template *SummaryCardTemplate) applyMetaValues(meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}

	if meta.Summary.Account.Icon.Icon != "" {
		template.SummaryCard.Summary.Account.Icon.Meta.Icon = meta.Summary.Account.Icon.Icon
	}
}
