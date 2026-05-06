module ui_toolkit_root

go 1.26.2

require (
	bar v0.0.0
	demo v0.0.0
	github.com/jezek/xgb v1.3.1
	search_tower v0.0.0
	toolkit v0.0.0
)

require (
	github.com/srwiley/oksvg v0.0.0-20221011165216-be6e8873101c // indirect
	github.com/srwiley/rasterx v0.0.0-20220730225603-2ab79fcdd4ef // indirect
	go.uber.org/mock v0.6.0 // indirect
	golang.org/x/image v0.38.0 // indirect
	golang.org/x/mod v0.33.0 // indirect
	golang.org/x/net v0.50.0 // indirect
	golang.org/x/sync v0.20.0 // indirect
	golang.org/x/sys v0.42.0 // indirect
	golang.org/x/text v0.35.0 // indirect
	golang.org/x/tools v0.42.0 // indirect
)

replace bar => ./apps/bar

replace demo => ./apps/demo

replace search_tower => ./apps/search_tower

replace toolkit => ./toolkit
