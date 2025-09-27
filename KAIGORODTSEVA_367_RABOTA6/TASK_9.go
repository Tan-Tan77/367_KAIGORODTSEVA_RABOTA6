package main

import ("fmt"
"sync"
"net/http"
)

var(

	mu sync.Mutex 
    counterOfSuccessfulHttp int
	counterOfWrongHttp int
)


func SearchHttp(httpString string, wg *sync.WaitGroup){
	mu.Lock()
	defer wg.Done()
	defer mu.Unlock()

    resp, err := http.Get(httpString)
	
	if(err!= nil){

		fmt.Println("Ошибка соедиения с",err)
		counterOfWrongHttp++
		return
	}else{
		counterOfSuccessfulHttp++
	}
resp.Body.Close()

}

func Report(https []string, wg *sync.WaitGroup){
mu.Lock()
defer wg.Done()
	defer mu.Unlock()
	fmt.Println("Количество успешных запросов:" , counterOfSuccessfulHttp)
fmt.Println("Количество неуспешных запросов:" , counterOfWrongHttp)
fmt.Println("--------------------------------")

}

func main(){


var https []string = []string{"https://purpleschool.ru/knowledge-base/article/goroutine-pools}",
"https://vk.com/im",
"https://ru.pinterest.com/pin/80150068366023467/",
"https://workspace.ktk-45.ru/",
"https://www.youtube.com/watch?v=ceIZrjNlKIg",
"https://web.telegram.org/a/#5720028884",
"https://localhost:7014/Home/Sells"}

	fmt.Println("Общее количество запросов:" , len(https))

var wg sync.WaitGroup


for _,http := range https{

wg.Add(2)
go SearchHttp(http,&wg)
go Report(https,&wg)

}
wg.Wait()

fmt.Println("Done")

}