package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"
)

type message struct{}

func dbHandle(num int) {
	log.Printf("worker %d 正在操作 db\n", num)
	time.Sleep(200 * time.Millisecond)
	log.Printf("worker %d 操作成功", num)
}

func main() {
	var rscCnt int32
	var workerCnt int
	fmt.Scan(&rscCnt, &workerCnt)
	queue1 := make(chan *message, rscCnt)
	queue2 := make(chan *message, rscCnt)
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT)

	for i := 0; i < int(rscCnt); i++ {
		queue1 <- new(message)
	}

	// 开三个 worker
	for i := 0; i < workerCnt; i++ {
		go func(num int) {
			for rscCnt > 0 {
				select {
				case <-queue1:
					queue2 <- new(message)
					fmt.Printf("worker %d 已消费 1 类资源\n", num)
				case <-queue2:
					dbHandle(num)
					fmt.Printf("worker %d 已消费 2 类资源\n", num)
					atomic.AddInt32(&rscCnt, -1)
				default:
					time.Sleep(200 * time.Millisecond)
				}
			}
		}(i)
	}

	<-sigCh
	close(queue1)
	close(queue2)
}
