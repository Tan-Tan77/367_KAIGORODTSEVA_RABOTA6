package main

import ("fmt"
"sync"
)




var(
	mu sync.Mutex
	store = map[string]int{

		"Копьютерная мышь":15,
		"Монитор":20,
		"Клавиатура":11,
		"Ноутбук":23,

	}

)


func SellTheProduct( name string, amount int, wg *sync.WaitGroup){
     mu.Lock()
	defer wg.Done()
	defer mu.Unlock()

	
	store[name] = store[name] - amount
		fmt.Println("Товар", name ,"продан в количестве ", amount)
	


}


func AddAmountOfProduct(name string, amountToAdd int, wg *sync.WaitGroup){
  mu.Lock()
	defer wg.Done()
	defer mu.Unlock()

	store[name] = store[name] + amountToAdd
	fmt.Println("Товар", name ,"пополнен на", amountToAdd)


}


func AddNewProduct(name string, amountToAdd int, wg *sync.WaitGroup){

	  mu.Lock()
	defer wg.Done()
	defer mu.Unlock()

	store[name] = amountToAdd
	fmt.Println("Новый товар", name ,"пополнен в количестве ", amountToAdd)


}




func main(){

fmt.Println("Работа интернет-магазина. Ассортимент склада: ")
fmt.Println(store)

var wg sync.WaitGroup



wg.Add(5)

go SellTheProduct("Ноутбук",4,&wg)
go AddAmountOfProduct("Ноутбук",10,&wg)
go SellTheProduct("Монитор",10,&wg)
go AddAmountOfProduct("Монитор",7,&wg)
go AddNewProduct("Графический планшет",9,&wg)


wg.Wait()


fmt.Println("Ассортимент склада:")
fmt.Println(store)

}