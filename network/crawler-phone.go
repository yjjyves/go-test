package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"regexp"
)

var (
	regPhone = `1[3456789]\d\s?\d{4}\s?\d{4}`
	reLinke  = ``
	reIdcard = ``
	reImg    = `https?://[^"]+?(\.((jpg)|(png)|(jpeg)|(gif)|(bmp)))`
)

func HandleError(errorInfo string, err error) {
	if err != nil {
		fmt.Println("http.Get异常", err)
	}
}

func getPhone(url string) {
	resp, err := http.Get(url)
	HandleError("", err)

	defer resp.Body.Close()

	pageBytes, err := ioutil.ReadAll(resp.Body) //2.读取页面内容
	pageStr := string(pageBytes)                // 字节转字符串

	re := regexp.MustCompile(regPhone) // 3.过滤数据，过滤手机号
	// -1代表取全部
	results := re.FindAllStringSubmatch(pageStr, -1)
	for _, result := range results {
		fmt.Println(result)
	}

}

func main() {
	getPhone("https://www.zhaohaowang.com/")

}
