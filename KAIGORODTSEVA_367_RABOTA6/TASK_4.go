package main 

import(
	"fmt"
	"sync"
"time"
)


var(

	mu sync.Mutex
    votes []int = []int{1,1,1,1,1,1}
)


func IncreaseVotes(wg *sync.WaitGroup){
defer wg.Done()
	mu.Lock()

    defer mu.Unlock()
	votes = append(votes,1,1,1)


	
}




func CountVotes(wg *sync.WaitGroup){

	defer wg.Done()
	mu.Lock()

	defer mu.Unlock()

	time.Sleep(time.Duration(1) * time.Millisecond)
	fmt.Println("Количество голосов: ", len(votes))


}


func  main(){
	
fmt.Println("Программа подсчёта голосов в реальном времени ")

    var wg sync.WaitGroup


	wg.Add(6)
   go CountVotes(&wg)
 
   go IncreaseVotes(&wg)
   go IncreaseVotes(&wg)
	go CountVotes(&wg)
    go IncreaseVotes(&wg)
	go CountVotes(&wg)
	

	 wg.Wait()
   fmt.Println("Итоговое количество голосов :", len(votes))


}