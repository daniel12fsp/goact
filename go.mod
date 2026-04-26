module my_bar_root

go 1.26.2

require (
	bar v0.0.0
	github.com/jezek/xgb v1.3.1
	ui_toolkit v0.0.0
)

require (
	github.com/srwiley/oksvg v0.0.0-20221011165216-be6e8873101c // indirect
	github.com/srwiley/rasterx v0.0.0-20220730225603-2ab79fcdd4ef // indirect
	golang.org/x/image v0.38.0 // indirect
	golang.org/x/net v0.35.0 // indirect
	golang.org/x/text v0.35.0 // indirect
)

replace bar => ./apps/bar

replace ui_toolkit => ./ui_toolkit
