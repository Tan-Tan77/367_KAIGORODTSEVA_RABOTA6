package main

import (
	"fmt"
	"sync"
)

var (
	mu sync.Mutex

	listOfcache = map[string]int{

		"cache1": 10,
		"cache2": 30,
		"cache3": 80,
		"cache4": 5,
		"cache5": 75,
	}
)

func ReadCacheWithoutTime(nameOfCache string,wg *sync.WaitGroup){

mu.Lock()
defer wg.Done()
defer mu.Unlock()


fmt.Println("Чтение без обновления отметки времени записи", nameOfCache)
fmt.Println(listOfcache[nameOfCache],"(в минутах)")
	fmt.Println("-------------")

}



func ReadCacheWithTime(nameOfCache string, wg *sync.WaitGroup){

mu.Lock()
defer wg.Done()
defer mu.Unlock()


fmt.Println("Чтение с обновлением отметки времени записи", nameOfCache)
fmt.Println("Начальное время:", listOfcache[nameOfCache], "(в минутах)")
listOfcache[nameOfCache] = listOfcache[nameOfCache] - 5


fmt.Println("Время после чтения:", listOfcache[nameOfCache], "(в минутах)")
	fmt.Println("-------------")
}


func main() {

	fmt.Println("Программа реализации кэша TTL")
	fmt.Println("Отображение кэша")
	fmt.Println(listOfcache)
	fmt.Println("-------------")

	var wg sync.WaitGroup
     

	wg.Add(3)
	go ReadCacheWithTime("cache5",&wg)
	go ReadCacheWithoutTime("cache1",&wg)
		go ReadCacheWithoutTime("cache5",&wg)

wg.Wait()
fmt.Println("Завершено")
}
