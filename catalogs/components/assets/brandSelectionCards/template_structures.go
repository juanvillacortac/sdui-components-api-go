package brandselectioncards

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type BrandSelectionCardsTemplate struct {
	BrandCards    []any           `json:"brandCards"`
	ID            string          `json:"id"`
	LabelListCard *map[string]any `json:"labelListCard,omitempty"`
	LabelIconCard *map[string]any `json:"labelIconCard,omitempty"`
	Required      bool            `json:"required"`
	Type          string          `json:"type"`
}

func (brandselectioncards BrandSelectionCardsTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(brandselectioncards)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewBrandSelectionCardsTemplateFromMap(data map[string]any) BrandSelectionCardsTemplate {
	var brandselectioncards BrandSelectionCardsTemplate
	if err := dynpages.UnmarshalMap(data, &brandselectioncards); err != nil {
		return BrandSelectionCardsTemplate{}
	}
	return brandselectioncards
}
