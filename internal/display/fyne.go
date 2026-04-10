package display

type FyneBackend struct {
	config *DisplayConfig
}

func NewFyneBackend() *FyneBackend {
	return &FyneBackend{}
}

func (b *FyneBackend) Name() string {
	return "fyne"
}

func (b *FyneBackend) Init(cfg *DisplayConfig) error {
	return ErrUnimplemented
}

func (b *FyneBackend) CreateBar(opts BarOptions) (BarSurface, error) {
	return nil, ErrUnimplemented
}

func (b *FyneBackend) ProcessEvents() error {
	return ErrUnimplemented
}

func (b *FyneBackend) Close() error {
	return ErrUnimplemented
}
