package button

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages/engine/componentinput"

var Schema = componentinput.ComponentInputSchema{
	Properties: []componentinput.InputPropertyDefinition{
		{
			Type:             componentinput.PropertyTypeObject,
			Key:              "text",
			Description:      "Texto del botón",
			Label:            "Texto",
			Bindable:         true,
			ObjectProperties: TextSchema("Siguiente", "#ffffff", 16, "center"),
		},
		{
			Type:             componentinput.PropertyTypeBoolean,
			Key:              "alwaysActive",
			Label:            "¿Siempre activo?",
			DefaultValue:     false,
			ObjectProperties: TextSchema("Siguiente", "#ffffff", 16, "center"),
		},
		{
			Type:        componentinput.PropertyTypeObject,
			Key:         "action",
			Description: "Acción del botón",
			ObjectProperties: []componentinput.InputPropertyDefinition{
				{
					Type:         componentinput.PropertyTypeSelect,
					Key:          "type",
					Label:        "Tipo de acción",
					Description:  "Acción que realizará el botón al ser presionado",
					DefaultValue: "",
					SelectOptions: []componentinput.SelectOption{
						{
							Label: "No hacer nada",
							Value: "none",
						},
						{
							Label: "Navegar a otra página",
							Value: "navigate",
						},
					},
					Bindable: false,
				},
				{
					Type:        componentinput.PropertyTypeString,
					Key:         "destination",
					Label:       "Destino de navegación",
					Description: "Key de la página para la cual se navegará al presionar el botón",
				},
			},
		},
		{
			Type:         componentinput.PropertyTypeColor,
			Key:          "enableBackgroundColor",
			Label:        "Color",
			Description:  "Color de fondo del botón",
			DefaultValue: "#333333",
			Bindable:     false,
		},
		{
			Type:         componentinput.PropertyTypeColor,
			Key:          "disableBackgroundColor",
			Label:        "Color del fondo del botón (deshabilitado)",
			Description:  "Color de fondo del botón cuando esté deshabilitado",
			DefaultValue: "#666666",
			Bindable:     false,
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
