package main

import (
	"fmt"
	"os"
)

func main() {
	if os.Args[1] != "" {
		phonetic := make(map[rune]string)
		alphabet := [36]rune{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l', 'm', 'n', 'o', 'p', 'q', 'r', 's', 't', 'u', 'v', 'w', 'x', 'y', 'z', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9'}
		phonetic2 := [36]string{"Alfa", "Bravo", "Charlie", "Delta", "Echo", "Foxtrot", "Golf", "Hotel", "India", "Juliett", "Kilo", "Lima", "Mike", "November", "Oscar", "Papa", "Quebec", "Romeo", "Sierra", "Tango", "Uniform", "Victor", "Whiskey", "X-ray", "Yankee", "Zulu", "Zero", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine"}
		for i, v := range phonetic2 {
			phonetic[alphabet[i]] = v
		}
		// fmt.Println(phonetic)
		var word string = os.Args[1]
		for _, v := range word {
			if v >= 97 && v <= 122 {
				fmt.Printf("%s ", phonetic[v])
			} else if v >= 65 && v <= 90 {
				fmt.Printf("%s ", phonetic[v+32])
			} else if v >= 48 && v <= 57{
				fmt.Printf("%s ", phonetic[v])
			}
			// fmt.Printf(" ")
		}
		// fmt.Printf(word)

	} else {
		panic("No arguments provided to phon.")
	}
}
