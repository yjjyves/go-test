package main

import (
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

func main() {
	burst := 12
	duration := time.Duration(1) * time.Millisecond
	limiter = rate.NewLimiter(rate.Every(duration), burst)

	var count = 500

	var wg sync.WaitGroup
	wg.Add(count)

	for i := 0; i < count; i++ {
		go func() {
			//resp, error := http.Get("https://smarthome-api-encrypt-pic-test.coli688.com/v1/api/pics?picKey=c2596cade8cce807febd43638886b27923c4cd9678f4d2b8abf3ecc3b9ebfbe6&keyId=006418967dbb61301&iv=e5d318e91f9178f8934bbe79c6849cea&dst=https%3A%2F%2Fcoli688-smart-home-pub-read-test.oss-cn-shenzhen.aliyuncs.com%2Fzh%2Fdetect%2F6ccc75bd7271431ce8rord%2F74020886-6ccc75bd7271431ce8rord-edf84988-5aa3-4fab-9abc-0e94058433fb-2109250006343S5-0-lp.jpg")
			resp, error := http.Get("http://localhost:8821/v1/api/pics?picKey=c2596cade8cce807febd43638886b27923c4cd9678f4d2b8abf3ecc3b9ebfbe6&keyId=006418967dbb61301&iv=e5d318e91f9178f8934bbe79c6849cea&dst=https%3A%2F%2Fcoli688-smart-home-pub-read-test.oss-cn-shenzhen.aliyuncs.com%2Fzh%2Fdetect%2F6ccc75bd7271431ce8rord%2F74020886-6ccc75bd7271431ce8rord-edf84988-5aa3-4fab-9abc-0e94058433fb-2109250006343S5-0-lp.jpg")
			defer wg.Done()
			if error != nil {
				//log.Panic("下载错误")
				log.Println("下载错误")
				return
			}

			defer resp.Body.Close()
			fmt.Println(resp.Status)
			fmt.Println(resp.Header)

			fmt.Printf("resp.Body: %v\n", resp.Body)

			// 读取响应主体
			_, err := io.Copy(ioutil.Discard, resp.Body)
			if err != nil {
				log.Panic("读取错误")
			}

		}()
	}
	wg.Wait()
	fmt.Println("=========================")
}
