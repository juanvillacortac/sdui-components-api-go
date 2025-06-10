package creditdetailcollection

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type CreditDetailCollectionTemplate struct {
	ID                    string `json:"id"`
	Required              bool   `json:"required"`
	SummaryQuotationCards []any  `json:"summaryQuotationCards"`
	Type                  string `json:"type"`
	Checkbox              *any   `json:"checkbox"`
	CheckboxWithLink      *any   `json:"checkboxWithLink"`
}

func (creditdetailcollection CreditDetailCollectionTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(creditdetailcollection)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewCreditDetailCollectionTemplateFromMap(data map[string]any) CreditDetailCollectionTemplate {
	var creditdetailcollection CreditDetailCollectionTemplate
	if err := dynpages.UnmarshalMap(data, &creditdetailcollection); err != nil {
		return CreditDetailCollectionTemplate{}
	}
	return creditdetailcollection
}
