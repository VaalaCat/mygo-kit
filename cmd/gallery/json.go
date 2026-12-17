package main

import (
	kit "github.com/VaalaCat/mygo-kit"
)

const jsonSample = `{"name":"mygo-kit","enabled":true,"features":["native","keyboard","streaming"],"limit":null}`

func init() {
	register(page{name: "JSON", order: 31, view: func() {
		kit.JSONView(jsonSample, kit.JSONOpt{HeightMode: kit.JSONFill})
	}})
}
