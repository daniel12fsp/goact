package demo

import (
	"fmt"

	"demo/components"

	dsl "toolkit/dsl"
	"toolkit/flux"
)

// amazonCities is the list of Amazonas cities for the suggest input demo.
var amazonCities = []string{
	"Manaus", "Parintins", "Manacapuru", "Itacoatiara", "Tefé",
	"Tabatinga", "Coari", "Iranduba", "Humaitá", "Autazes",
	"Benjamin Constant", "Boca do Acre", "Borba", "Carauari", "Codajás",
	"Eirunepé", "Lábrea", "Manicoré", "Maués", "Santo Antônio do Içá",
	"Alvarães", "Amaturá", "Anamã", "Anori", "Apuí",
	"Atalaia do Norte", "Barcelos", "Barreirinha", "Beruri",
	"Boa Vista do Ramos", "Caapiranga", "Canutama", "Careiro",
	"Careiro da Várzea",
}

// RenderRoot builds the DSL element tree for the demo window.
func RenderRoot(onClose func(), store *flux.Store) dsl.Element {
	return dsl.Window(map[string]any{
		"title":  "demo",
		"width":  1920,
		"height": 1080,
		"style": map[string]any{
			"position":    "top",
			"font":        "FiraCode Nerd Font",
			"maxUpdateHz": 30,
		},
		"onKeyPress": func(ev *dsl.KeyEvent) {
			if ev.KeySym == dsl.KeySymEscape && onClose != nil {
				onClose()
				ev.StopPropagation()
			}
		},
	},
		dsl.Scrollable(map[string]any{},
			dsl.Flex(map[string]any{"direction": "column", "justify": "flex-start", "gap": 1},
				dsl.Button("Close", map[string]any{"name": "demo-close", "onClick": func() {
					if onClose != nil {
						onClose()
					}
				}}),
				dsl.Flex(map[string]any{"direction": "row", "justify": "flex-start", "align": "flex-start", "gap": 1},
					components.SuggestInputDemo(amazonCities, store, func(city string) {
						fmt.Printf("city clicked: %s\n", city)
					}),
				),
			),
		),
	)
}
