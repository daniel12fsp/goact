package space

type componentConfig struct {
	Background string
}

func defaultConfig() componentConfig {
	return componentConfig{Background: ""}
}
