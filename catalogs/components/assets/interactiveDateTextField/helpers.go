package interactivedatetextfield

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func (template *InteractiveDateTextFieldTemplate) applyMetaValues(ctx context.Context, meta Meta) {
	if meta.DateFormat != "" {
		template.DateFormat = meta.DateFormat
	}

	if meta.ErrorLabel.Meta.TextColor != "" {
		template.ErrorLabel.Meta.TextColor = meta.ErrorLabel.Meta.TextColor
	}

	if meta.ErrorLabel.Meta.TextSize != 0 {
		template.ErrorLabel.Meta.TextSize = meta.ErrorLabel.Meta.TextSize
	}

	if meta.ErrorLabel.Meta.WeightFont != "" {
		template.ErrorLabel.Meta.WeightFont = meta.ErrorLabel.Meta.WeightFont
	}

	if meta.IconRight.Meta.Icon != "" {
		template.IconRight.Meta.Icon = meta.IconRight.Meta.Icon
	}

	if meta.ID != "" {
		template.ID = meta.ID
	}

	if meta.IsEnable {
		template.IsEnable = meta.IsEnable
	}

	if meta.KeyboardType != "" {
		template.KeyboardType = meta.KeyboardType
	}

	if meta.CustomBorderColor != nil {
		template.CustomBorderColor = meta.CustomBorderColor
	}

	if meta.MaxDate != 0 {
		template.MaxDate = &meta.MaxDate
	} else {
		t := time.Now()
		fmt.Println(t)
		seconds := int(t.Unix())
		seconds *= 1000
		template.MaxDate = &seconds
	}

	if meta.MaxLength != 0 {
		template.MaxLength = meta.MaxLength
	}

	if meta.MinDate != 0 {
		template.MinDate = meta.MinDate
	}

	if meta.MinLength != 0 {
		template.MinLength = meta.MinLength
	}

	if meta.Required {
		template.Required = meta.Required
	}

	if meta.TextField.Meta.Text != "" {
		template.TextField.Meta.Text = meta.TextField.Meta.Text
	}

	if meta.TextField.Meta.TextColor != "" {
		template.TextField.Meta.TextColor = meta.TextField.Meta.TextColor
	}

	if meta.TextField.Meta.TextSize != 0 {
		template.TextField.Meta.TextSize = meta.TextField.Meta.TextSize
	}

	if meta.TextField.Meta.WeightFont != "" {
		template.TextField.Meta.WeightFont = meta.TextField.Meta.WeightFont
	}

	if meta.TextField.PlaceHolder.Meta.Text != "" {
		template.TextField.PlaceHolder.Meta.Text = meta.TextField.PlaceHolder.Meta.Text
	}

	if meta.TextField.PlaceHolder.Meta.TextColor != "" {
		template.TextField.PlaceHolder.Meta.TextColor = meta.TextField.PlaceHolder.Meta.TextColor
	}

	if meta.TextField.PlaceHolder.Meta.TextSize != 0 {
		template.TextField.PlaceHolder.Meta.TextSize = meta.TextField.PlaceHolder.Meta.TextSize
	}

	if meta.TextField.PlaceHolder.Meta.WeightFont != "" {
		template.TextField.PlaceHolder.Meta.WeightFont = meta.TextField.PlaceHolder.Meta.WeightFont
	}

	if meta.Title.Meta.Text != "" {
		template.Title.Meta.Text = meta.Title.Meta.Text
	}

	if meta.Title.Meta.TextColor != "" {
		template.Title.Meta.TextColor = meta.Title.Meta.TextColor
	}

	if meta.Title.Meta.TextSize != 0 {
		template.Title.Meta.TextSize = meta.Title.Meta.TextSize
	}

	if meta.Title.Meta.WeightFont != "" {
		template.Title.Meta.WeightFont = meta.Title.Meta.WeightFont
	}

	template.applyValidationErrorsValues(ctx, meta)

	for i, content := range meta.BottomSheet.Content {
		if content.Description != nil {
			if content.Description.Meta.Text != "" {
				template.BottomSheet.Content[i].Description.Meta.Text = content.Description.Meta.Text
				template.BottomSheet.Content[i].Description.Meta.TextAlignment = content.Description.Meta.TextAlignment
				template.BottomSheet.Content[i].Description.Meta.TextColor = content.Description.Meta.TextColor
				template.BottomSheet.Content[i].Description.Meta.TextSize = content.Description.Meta.TextSize
				template.BottomSheet.Content[i].Description.Meta.WeightFont = content.Description.Meta.WeightFont
			}
		}

		if content.Title != nil {
			if content.Title.Meta.Text != "" {
				template.BottomSheet.Content[i].Title.Meta.Text = content.Title.Meta.Text
				template.BottomSheet.Content[i].Title.Meta.TextAlignment = content.Title.Meta.TextAlignment
				template.BottomSheet.Content[i].Title.Meta.TextColor = content.Title.Meta.TextColor
				template.BottomSheet.Content[i].Title.Meta.TextSize = content.Title.Meta.TextSize
				template.BottomSheet.Content[i].Title.Meta.WeightFont = content.Title.Meta.WeightFont
			}

		}
	}

	if meta.BottomSheet.Title != nil {
		if meta.BottomSheet.Title.Meta.Text != "" {
			template.BottomSheet.Title.Meta.Text = meta.BottomSheet.Title.Meta.Text
			template.BottomSheet.Title.Meta.TextAlignment = meta.BottomSheet.Title.Meta.TextAlignment
			template.BottomSheet.Title.Meta.TextColor = meta.BottomSheet.Title.Meta.TextColor
			template.BottomSheet.Title.Meta.TextSize = meta.BottomSheet.Title.Meta.TextSize
			template.BottomSheet.Title.Meta.WeightFont = meta.BottomSheet.Title.Meta.WeightFont
		}

	}
}

func (template *InteractiveDateTextFieldTemplate) applyValidationErrorsValues(ctx context.Context, meta Meta) {
	singleValidations := append([]TemplateValidationError{}, template.SingleValidation...)

	if !meta.OmitLengthValidation {
		minLengthTextVal, _ := dynpages.NewHandlerHelpers(ctx).ExecDirective("$parse:locales.yaml?.errorMinLength.(lang)")
		maxLengthTextVal, _ := dynpages.NewHandlerHelpers(ctx).ExecDirective("$parse:locales.yaml?.errorMaxLength.(lang)")
		minLengthText, _ := minLengthTextVal.(string)
		maxLengthText, _ := maxLengthTextVal.(string)
		rMin := fmt.Sprintf("^.{%v,}$", template.MinLength)
		rMax := fmt.Sprintf("^.{0,%v}$", template.MaxLength)
		if minLengthText != "" {
			item := TemplateValidationError{
				ID:          "errorMinLength",
				RegexInline: rMin,
				Text:        fmt.Sprintf(minLengthText, template.MinLength),
			}
			singleValidations = append(singleValidations, item)
		}
		if maxLengthText != "" {
			item := TemplateValidationError{
				ID:          "errorMaxLength",
				RegexInline: rMax,
				Text:        fmt.Sprintf(minLengthText, template.MaxLength),
			}
			singleValidations = append(singleValidations, item)
		}
	}

	if meta.ReplaceSingleValidations {
		singleValidations = make([]TemplateValidationError, 0)
		for id, value := range meta.SingleValidations {
			singleValidations = append(singleValidations, TemplateValidationError{
				ID:          id,
				Text:        value.Text,
				RegexInline: value.RegexInline,
			})
		}
	} else {
		dict := map[string]int{}
		for i, v := range singleValidations {
			dict[v.ID] = i
		}
		for id, value := range meta.SingleValidations {
			idx, ok := dict[id]
			if ok {
				if value.Text != "" {
					singleValidations[idx].Text = value.Text
				}
				if value.RegexInline != "" {
					singleValidations[idx].RegexInline = value.RegexInline
				}
				continue
			} else {
				singleValidations = append(singleValidations, TemplateValidationError{
					ID:          id,
					Text:        value.Text,
					RegexInline: value.RegexInline,
				})
			}
		}
	}
	template.SingleValidation = singleValidations

	multipleValidations := append([]any{}, template.MultipleValidation...)
	dict := map[string]int{}
	for i, v := range multipleValidations {
		data, _ := dynpages.ToMap(v)
		if id, ok := data["id"].(string); ok {
			dict[id] = i
		}
	}
	for id, value := range meta.MultipleValidations {
		idx, ok := dict[id]
		if ok {
			var templateData TemplateValidationError
			jsonData, err := json.Marshal(multipleValidations[idx])
			if err != nil {
				panic(err)
			}
			if err := json.Unmarshal(jsonData, &templateData); err != nil {
				panic(err)
			}
			if value.Text != "" {
				templateData.Text = value.Text
			}
			if value.RegexInline != "" {
				templateData.RegexInline = value.RegexInline
			}
			multipleValidations[idx] = templateData
			continue
		} else {
			multipleValidations = append(multipleValidations, TemplateValidationError{
				ID:          id,
				Text:        value.Text,
				RegexInline: value.RegexInline,
			})
		}
	}
	template.MultipleValidation = multipleValidations

	if meta.ReplaceMultipleValidations {
		multipleValidations = make([]any, 0)
		for id, value := range meta.MultipleValidations {
			multipleValidations = append(multipleValidations, TemplateValidationError{
				ID:          id,
				Text:        value.Text,
				RegexInline: value.RegexInline,
			})
		}
	}

	template.ValidationErrors = template.SingleValidation
}
