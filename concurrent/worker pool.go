package main

import (
	"fmt"
	"math/rand"
)

type Job struct {
	Id      int
	RandNum int
}

type Result struct {
	Sum int
	job *Job
}

func main() {
	jobChan := make(chan *Job, 128)
	resultChan := make(chan *Result, 128)

	creatPool(64, jobChan, resultChan)

	go func(resultChan chan *Result) {
		for result := range resultChan {
			fmt.Printf("job id:%v randnum:%v result:%d\n ", result.job.Id, result.job.RandNum, result.Sum)
		}
	}(resultChan)

	var id int
	for {
		id++
		r_num := rand.Int()
		job := &Job{
			Id:      id,
			RandNum: r_num,
		}
		jobChan <- job
	}

}

func creatPool(num int, jobChan chan *Job, resultChan chan *Result) {
	for i := 0; i < num; i++ {
		go func(jobChan chan *Job, resultChan chan *Result) {
			for job := range jobChan {
				r_num := job.RandNum //拿到随机数
				var sum int
				for r_num != 0 {
					tmp := r_num % 10
					sum += tmp
					r_num /= 10
				}

				// 想要的结果是Result

				r := &Result{
					job: job,
					Sum: sum,
				}
				resultChan <- r

			}
		}(jobChan, resultChan)
	}
}
