package main

import (
	"fmt"

	"github.com/antchfx/htmlquery"
)

func main() {

	doc, err := htmlquery.LoadURL("https://geekr.dev/golang-tutorial")
	if err != nil {
		panic(`not a valid XPath expression.`)
	}

	nodes := htmlquery.Find(doc, `//*[@id="loop-container"]/div/article/div[2]/div[2]`)

	for _, node := range nodes {
		content := htmlquery.FindOne(node, "")

		fmt.Println(content.Data)
		fmt.Println(content.Type)

	}

}
