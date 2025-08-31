package main

import (
	"fmt"

	"github.com/grafana/sobek"
	"github.com/mmcdole/gofeed"
	"github.com/rs/zerolog/log"
)

const script = `
function filter(items) {
	return items.filter(item => item.Title.match(/title/i))
}
`

var items = []*gofeed.Item{
	{
		Title: "Test1",
		Link:  "https://example.com/Test1",
	},
	{
		Title: "Test2",
		Link:  "https://example.com/Test2",
	},
	{
		Title: "Test3 Title",
		Link:  "https://example.com/Test3",
	},
}

func main() {
	vm := sobek.New()
	if _, err := vm.RunScript("script", script); err != nil {
		log.Fatal().Err(err).Msg("run script")
	}
	filter, ok := sobek.AssertFunction(vm.Get("filter"))
	if !ok {
		log.Fatal().Msg("not a function")
	}

	res, err := filter(sobek.Undefined(), vm.ToValue(items))
	if err != nil {
		panic(err)
	}
	result := res.Export()
	resultItems := result.([]any)
	for i, value := range resultItems {
		fmt.Printf("%d %+v\n", i, value)
	}
}
