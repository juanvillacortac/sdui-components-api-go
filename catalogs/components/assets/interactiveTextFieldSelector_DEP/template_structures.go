package interactivetextfieldselector_dep

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type ButtonSheetContent struct {
	Description struct {
		Meta MetaTextAlignment `json:"meta"`
	} `json:"description"`
}

type InteractiveTextFieldTemplate struct {
	BottomSheet struct {
		Content []ButtonSheetContent `json:"content"`
		Title   struct {
			Meta MetaTextAlignment `json:"meta"`
		} `json:"title"`
	} `json:"bottomSheet"`
	ErrorLabel struct {
		Meta MetaText `json:"meta"`
	} `json:"errorLabel"`
	ID                string             `json:"id"`
	CustomBorderColor *string            `json:"customBorderColor,omitempty"`
	IsEnable          bool               `json:"isEnable"`
	KeyboardType      string             `json:"keyboardType"`
	MaxLength         int                `json:"maxLength"`
	MinLength         int                `json:"minLength"`
	Required          bool               `json:"required"`
	SingleValidation  []SingleValidation `json:"singleValidation"`
	TextField         struct {
		Meta        MetaText `json:"meta"`
		PlaceHolder struct {
			Meta MetaText `json:"meta"`
		} `json:"placeHolder"`
	} `json:"textField"`
	Title struct {
		Meta MetaText `json:"meta"`
	} `json:"title"`
	Type string `json:"type"`
}

type TemplateItems struct {
	Icon                 string                        `json:"icon"`
	ID                   string                        `json:"id"`
	InteractiveTextField *InteractiveTextFieldTemplate `json:"interactiveTextField,omitempty"`
	IsEnabled            bool                          `json:"isEnabled"`
	IsSelected           bool                          `json:"isSelected"`
	Label                struct {
		Meta Label `json:"meta"`
	} `json:"label"`
}
type InteractiveTextFieldSelectorTemplate struct {
	ID                  string `json:"id"`
	InteractiveSelector struct {
		HasSingleSelection bool            `json:"hasSingleSelection"`
		Items              []TemplateItems `json:"items"`
	} `json:"interactiveSelector"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
}

func (interactivetextfieldselector InteractiveTextFieldSelectorTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(interactivetextfieldselector)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewInteractiveTextFieldSelectorTemplateFromMap(data map[string]any) InteractiveTextFieldSelectorTemplate {
	var interactivetextfieldselector InteractiveTextFieldSelectorTemplate
	if err := dynpages.UnmarshalMap(data, &interactivetextfieldselector); err != nil {
		return InteractiveTextFieldSelectorTemplate{}
	}
	return interactivetextfieldselector
}
