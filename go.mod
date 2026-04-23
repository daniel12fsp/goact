module bar

go 1.26.2

require github.com/jezek/xgb v1.3.1

require ui_toolkit v0.0.0-00010101000000-000000000000 // indirect

replace bar => ./apps/bar

replace ui_toolkit => ./ui_toolkit
