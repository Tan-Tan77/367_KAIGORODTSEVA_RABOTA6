package main

import (
	"fmt"
	"sync"
	"time"
)

type Log struct {
	DB   string
	Time time.Duration
	IP   string
	Code int
}

var (
	mu sync.Mutex

	log1 Log
	log2 Log
	log3 Log
)

func WriteDB(log *Log, db string, wg *sync.WaitGroup) {
	mu.Lock()
	defer wg.Done()
	defer mu.Unlock()

	log.DB = db

}

func WriteTime(log *Log, time time.Duration, wg *sync.WaitGroup) {
	mu.Lock()
	defer wg.Done()
	defer mu.Unlock()

	log.Time = time

}

func WriteIP(log *Log, IP string, wg *sync.WaitGroup) {
	mu.Lock()
	defer wg.Done()
	defer mu.Unlock()

	log.IP = IP

}

func WriteCode(log *Log, code int, wg *sync.WaitGroup) {
	mu.Lock()
	defer wg.Done()
	defer mu.Unlock()

	log.Code = code

}

func BuildLog(log Log) {
	mu.Lock()
	defer mu.Unlock()

	fmt.Printf("Вывод лога \t %s %s  %s code_error: %d\n",
		log.DB,
		log.Time,
		log.IP,
		log.Code,
	)

}

func main() {

	fmt.Println("Программа сбора логов разными горутинами")

	var wg sync.WaitGroup

	wg.Add(12)

	go WriteDB(&log1, "database1", &wg)
	go WriteTime(&log1, 3*time.Second, &wg)
	go WriteIP(&log1, "185.25.38.188", &wg)
	go WriteCode(&log1, 404, &wg)

	go WriteDB(&log2, "database2", &wg)
	go WriteTime(&log2, 5*time.Second, &wg)
	go WriteIP(&log2, "134.13.38.100", &wg)
	go WriteCode(&log2, 500, &wg)

	go WriteDB(&log3, "database3", &wg)
	go WriteTime(&log3, 1*time.Second, &wg)
	go WriteIP(&log3, "140.13.18.110", &wg)
	go WriteCode(&log3, 400, &wg)

	wg.Wait()
	BuildLog(log1)
	BuildLog(log2)
	BuildLog(log3)
	fmt.Print("Done")

}
