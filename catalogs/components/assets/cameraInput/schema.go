package camerainput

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
			DefaultValue: true,
			Label:        "Es un campo obligatorio",
			Description:  "Indica si es obligatorio llenar este campo para pasar a otra página",
			Type:         componentinput.PropertyTypeBoolean,
		},
		{
			Type:             componentinput.PropertyTypeObject,
			Key:              "title",
			Label:            "Título",
			Bindable:         true,
			Required:         true,
			ObjectProperties: TextSchema("Carga una imagen", "#000000", 16, "left"),
		},
		{
			Type:             componentinput.PropertyTypeObject,
			Key:              "subtitle",
			Label:            "Subtítulo",
			Bindable:         true,
			Required:         true,
			ObjectProperties: TextSchema("Carga una imagen o toma una fotografía", "#000000", 16, "left"),
		},
		{
			Type:             componentinput.PropertyTypeObject,
			Key:              "success",
			Label:            "Título en caso de estar lleno el campo",
			Bindable:         true,
			Required:         false,
			ObjectProperties: TextSchema("¡Todo listo!", "#003865", 14, "left"),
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
			Type:         componentinput.PropertyTypeColor,
			Key:          "color",
			Label:        "Color",
			Description:  "Color del texto",
			DefaultValue: "#003865",
			Bindable:     false,
		},
	}
}
