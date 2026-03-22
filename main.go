package main

import (
	"fmt"
	"io"
	"net/http"

	"github.com/grafana/sobek"
	"github.com/mmcdole/gofeed"
	"github.com/rs/zerolog/log"
)

const script = `
function filter(items) {
	return items.filter(item => item.Title.match(/title/i))
}

function process() {
	const rawBody = fetch("https://fakestoreapi.com/users")
	const users = JSON.parse(rawBody)
	return users.
		filter(user => user.id !== 1).
		map(user => ({
				Title: user.id.toString() + " " + user.email,
				Link: user.username + "@" + user.password,
		}))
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
	console := vm.NewObject()
	console.Set("log", func(v any) {
		fmt.Println(v)
	})
	vm.Set("console", console)
	vm.Set("fetch", func(url string) string {
		resp, _ := http.Get(url)
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)

		return string(body)
	})

	if _, err := vm.RunScript("script", script); err != nil {
		log.Fatal().Err(err).Msg("run script")
	}
	filter, ok := sobek.AssertFunction(vm.Get("filter"))
	if !ok {
		log.Fatal().Msg("not a function")
	}
	process, ok := sobek.AssertFunction(vm.Get("process"))
	if !ok {
		log.Fatal().Msg("not a function")
	}

	filterResult, err := filter(sobek.Undefined(), vm.ToValue(items))
	if err != nil {
		log.Fatal().Err(err).Msg("call filter")
	}
	result := filterResult.Export()
	resultItems := result.([]any)
	for i, value := range resultItems {
		fmt.Printf("%d %+v\n", i, value)
	}

	processResult, err := process(sobek.Undefined())
	if err != nil {
		log.Fatal().Err(err).Msg("call process")
	}
	result = processResult.Export()
	resultItems = result.([]any)
	for i, value := range resultItems {
		fmt.Printf("%d %+v\n", i, value)
	}
}
