package main

import("fmt"
"sync"
"time"
)



func WriteMassage(number int,wg *sync.WaitGroup, tasks <-chan int, results chan int){

	
defer wg.Done()
	
for  task := range tasks{

fmt.Println("Обработка сообщения",task , "горутиной", number)
time.Sleep(time.Millisecond)

results <- 1

}

CountMassages(results)


}

func CountMassages(results chan int){



fmt.Println("На данный момент получено ",len(results), "сообщений")


}


func main(){

tasks := make(chan int,10)
results := make(chan int,10)
var wg sync.WaitGroup

for i := 1; i<= 10;i++{

tasks <- i

}
close(tasks)

for i:=1 ;i <= 4; i++{

	wg.Add(1)
	go WriteMassage(i,&wg,tasks,results)

	
}

wg.Wait()

	
fmt.Println("Done")

}