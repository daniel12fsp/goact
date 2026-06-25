package main

import (
	app "toolkit/apps/datepicker/app"
	"toolkit/framework"
)

func main() {
	framework.Main(app.New(app.DefaultConfig()))
}
