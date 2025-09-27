package main

import ("fmt"
"sync"
)


var (
	mu sync.Mutex
listOfTasks = []int {1,2,3,4,5,6,7}

)

func Add(n int, wg *sync.WaitGroup){
defer wg.Done()
mu.Lock()
defer mu.Unlock()

listOfTasks = append(listOfTasks,n)


fmt.Println("Новая задача добавлена")
 fmt.Println("Новый список")
 fmt.Println(listOfTasks)


}


func DeleteUsedTask(number int, wg *sync.WaitGroup){
defer wg.Done()
mu.Lock()
defer mu.Unlock()
listOfTasks = append(listOfTasks[:number],listOfTasks[number+1:]...)
fmt.Println("Задача удалена ")

 

}

func ReadTask(number int, wg *sync.WaitGroup){
defer wg.Done()
mu.Lock()
defer mu.Unlock()
fmt.Println("Задача номер",number ,"прочитана (отчёт с 0)")
	 
}




func main(){
 var wg sync.WaitGroup
fmt.Println("Исходный список задач:", listOfTasks)

wg.Add(3)

go DeleteUsedTask(4,&wg)
go ReadTask(4,&wg)
go Add(8,&wg)


wg.Wait()


fmt.Println("Итоговый список задач:", listOfTasks)
}