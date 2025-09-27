package main

import ("fmt"
"sync"
)
  var booked string = "Забронировано"
	var free string ="Свободно"

var(
	mu sync.Mutex
	seats = make(map[int]string)
)


func AddToMap(){

mu.Lock()
defer mu.Unlock()

	for i:=1; i<=38;i++{

		seats[i] = free


	}



}

func BookSeat(user string,number int, wg *sync.WaitGroup){

mu.Lock()
defer wg.Done()
defer mu.Unlock()

if(seats[number] == booked ){

fmt.Println("Место",number," уже куплено!",user,"не забронировал место")}else{
seats[number] = booked
fmt.Println("Место",number," успешно забронировано!",user,"забронировал место")
}
}





func main(){

AddToMap()

var user1 string = "Пользователь 1"
var user2 string = "Пользователь 2"
var user3 string = "Пользователь 3"
var wg sync.WaitGroup

fmt.Println("3 Пользователя бронируют одно место одновременно: ")

wg.Add(3)
go BookSeat(user1,11,&wg)
go BookSeat(user2,11,&wg)
go BookSeat(user3,11,&wg)
wg.Wait()

fmt.Println("Done")

}