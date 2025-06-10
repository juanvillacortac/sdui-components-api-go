package accountselectoritem

func (template *AccountSelectorItemTemplate) applyMetaValues(meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.Name != "" {
		template.Name = meta.Name
	}
	if meta.FormattedAccount != "" {
		template.FormattedAccount = meta.FormattedAccount
	}
	if meta.Type != "" {
		template.Type = meta.Type
	}
	if meta.Currency != "" {
		template.Currency = meta.Currency
	}
	template.MinimumAmount = meta.MinimumAmount
	template.MaximumAmount = meta.MaximumAmount
	if meta.Balance != "" {
		template.Balance = meta.Balance
	}
	if meta.Icon != "" {
		template.Icon = meta.Icon
	}
}
