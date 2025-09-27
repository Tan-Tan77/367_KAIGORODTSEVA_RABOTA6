package main 

import ("fmt")



var listOfCache = map[int]string{

	1:"QUERY NUMBER 1",
    2:"QUERY NUMBER 2",
 3:"QUERY NUMBER 3",
 4:"QUERY NUMBER 4",

}

func ReadCache(number int)string{return listOfCache[number]}


func main(){

fmt.Println("Прочтение кэша. Введите номер для прочтения (от 1 до 4):")
var n int
fmt.Scan(&n)
fmt.Println("Кэш: ")
fmt.Println(ReadCache(n))



}