package main 

import("fmt"
"time"
)

var newWiev = make(chan int)
var amountOfWievs_ch = make(chan int)

func IncreaseWiev(amount int) {newWiev <- amount}

func GetWievs()int{return <- amountOfWievs_ch}


func ChooseFunc(){

	var amountOfWievs int


	for{


		select{

		case amount := <- newWiev:
			amountOfWievs += amount
		case amountOfWievs_ch <- amountOfWievs:

		}


	}
}


func main(){



fmt.Println("Подсчёт количества просмотров страниц (потокобезопасно)")

go ChooseFunc()
fmt.Println("Увеличение на 100")
go IncreaseWiev(100)
time.Sleep(time.Duration(1*time.Millisecond))
fmt.Println("Увеличение на 20")
go IncreaseWiev(20)
time.Sleep(time.Duration(1*time.Millisecond))
fmt.Println("Итоговое количество:", GetWievs())



}