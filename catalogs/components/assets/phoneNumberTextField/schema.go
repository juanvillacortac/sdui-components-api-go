package phonenumbertextfield

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages/engine/componentinput"

var Schema = componentinput.ComponentInputSchema{
	Properties: []componentinput.InputPropertyDefinition{
		{
			Key:         "id",
			Required:    true,
			Label:       "Id del componente",
			Description: "Id único del componente (para los parámetros)",
			Type:        componentinput.PropertyTypeString,
		},
		{
			Key:          "required",
			Required:     false,
			DefaultValue: false,
			Label:        "Es un campo obligatorio",
			Description:  "Indica si es obligatorio llenar este campo para pasar a otra página",
			Type:         componentinput.PropertyTypeBoolean,
		},
		{
			Key:          "minLength",
			Required:     false,
			DefaultValue: 8,
			Label:        "Mínimo de caracteres",
			Type:         componentinput.PropertyTypeNumber,
		},
		{
			Key:          "maxLength",
			Required:     false,
			DefaultValue: 8,
			Label:        "Máximo de caracteres",
			Type:         componentinput.PropertyTypeNumber,
		},
		{
			Type:             componentinput.PropertyTypeObject,
			Key:              "title",
			Label:            "Título",
			Bindable:         true,
			Required:         true,
			ObjectProperties: TextSchema("Título del campo", "#000000", 16, "left"),
		},
		{
			Type:             componentinput.PropertyTypeObject,
			Key:              "subtitle",
			Label:            "Subtítulo",
			Bindable:         true,
			Required:         false,
			ObjectProperties: TextSchema("Subtítulo del campo", "#000000", 14, "left"),
		},
		{
			Type:             componentinput.PropertyTypeObject,
			Key:              "text",
			Description:      "Texto del campo de texto",
			Label:            "Texto",
			Bindable:         true,
			Required:         false,
			ObjectProperties: TextSchema("", "#222222", 14, "left"),
		},
		{
			Key:          "regex",
			Required:     true,
			Label:        "Expresión regular de validación del número",
			DefaultValue: "^([3-5]{1})[0-9]*?$",
			Type:         componentinput.PropertyTypeString,
		},
		{
			Key:          "prefixIcon",
			Required:     true,
			Label:        "Ícono de la bandera del país para el número telefónico",
			DefaultValue: "https://flagcdn.com/gt.svg",
			Type:         componentinput.PropertyTypeString,
		},
		{
			Type:             componentinput.PropertyTypeObject,
			Key:              "prefixText",
			Label:            "Prefijo del número de celular",
			Bindable:         true,
			Required:         true,
			ObjectProperties: TextSchema("+502", "#829DB4", 14, "left"),
		},
		{
			Type:             componentinput.PropertyTypeObject,
			Key:              "placeholder",
			Description:      "Placeholder del campo de texto",
			Label:            "Placeholder",
			Bindable:         true,
			Required:         false,
			ObjectProperties: TextSchema("ej: 51234567", "#829DB4", 14, "left"),
		},
	},
}

func TextSchema(defaultText string, color string, size int, alignment string) []componentinput.InputPropertyDefinition {
	return []componentinput.InputPropertyDefinition{
		{
			Type:         componentinput.PropertyTypeString,
			Key:          "value",
			Label:        "Texto",
			DefaultValue: defaultText,
			Bindable:     true,
		},
		{
			Type:         componentinput.PropertyTypeSelect,
			Key:          "alignment",
			Label:        "Alineación",
			Description:  "Alinceación del texto",
			DefaultValue: alignment,
			SelectOptions: []componentinput.SelectOption{
				{
					Label: "Izquierda",
					Value: "left",
				},
				{
					Label: "Centro",
					Value: "center",
				},
				{
					Label: "Derecha",
					Value: "right",
				},
			},
			Bindable: false,
		},
		{
			Type:         componentinput.PropertyTypeColor,
			Key:          "color",
			Label:        "Color",
			Description:  "Color del texto",
			DefaultValue: color,
			Bindable:     false,
		},
		{
			Type:         componentinput.PropertyTypeNumber,
			Key:          "size",
			Label:        "Tamaño de la fuente (en pixeles)",
			Description:  "Color del texto",
			DefaultValue: size,
			Bindable:     false,
			ValidationRules: []componentinput.ValidationRule{
				{
					Type:    "minNumericValue",
					Value:   6,
					Message: "El valor debe ser mayor o igual a 6 pixeles",
				},
				{
					Type:    "maxNumericValue",
					Value:   72,
					Message: "El valor debe ser menor o igual a 72 pixeles",
				},
			},
		},
		{
			Type:         componentinput.PropertyTypeSelect,
			Key:          "weightFont",
			Label:        "Peso de la fuente",
			DefaultValue: "bold",
			SelectOptions: []componentinput.SelectOption{
				{
					Label: "Regular",
					Value: "regular",
				},
				{
					Label: "Bold",
					Value: "bold",
				},
			},
			Bindable: false,
		},
	}
}
