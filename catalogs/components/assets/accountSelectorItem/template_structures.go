package accountselectoritem

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type AccountSelectorItemTemplate struct {
	Balance          string  `json:"balance" yaml:"balance"`
	Currency         string  `json:"currency" yaml:"currency"`
	FormattedAccount string  `json:"formattedAccount" yaml:"formattedAccount"`
	ID               string  `json:"id" yaml:"id"`
	Icon             string  `json:"icon" yaml:"icon"`
	MaximumAmount    float64 `json:"maximumAmount" yaml:"maximumAmount"`
	MinimumAmount    float64 `json:"minimumAmount" yaml:"minimumAmount"`
	Name             string  `json:"name" yaml:"name"`
	Type             string  `json:"type" yaml:"type"`
}

func (accountselectoritem AccountSelectorItemTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(accountselectoritem)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewAccountSelectorItemTemplateFromMap(data map[string]any) AccountSelectorItemTemplate {
	var accountselectoritem AccountSelectorItemTemplate
	if err := dynpages.UnmarshalMap(data, &accountselectoritem); err != nil {
		return AccountSelectorItemTemplate{}
	}
	return accountselectoritem
}
