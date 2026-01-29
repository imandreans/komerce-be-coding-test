package main

import (
	"fmt"
	"strings"
)

func sortChars(words string) {
	var vowel_chars string
	var consonant_chars string

	vowels := "aiueo"

	words = strings.ToLower(words)
	words = strings.ReplaceAll(words, " ", "")
	for char := range len(words) {
		if strings.Contains(vowels, string(words[char])){
			vowel_chars += string(words[char])
		}else{
			consonant_chars += string(words[char])
		}
	}

	fmt.Println(vowel_chars)
	fmt.Println(consonant_chars)
}

func psbb(n int, arr []int) {
	max_capacity := 4
	num_bus_needed := 0
	num_passengers := 0
	if n != len(arr){
		fmt.Printf("Input must be equal with count of family")
		return
	}

	for i := range len(arr){
		num_passengers+= arr[i]
		if arr[i] >= max_capacity || num_passengers < max_capacity {
			num_bus_needed+=1
		}else{
			num_passengers = 0
		}
	}

	fmt.Println(num_bus_needed)
}

func main() {
	sortChars("Sample Case")

	arr := []int{1,2,4,3,3}
	psbb(5, arr)
	// [5]int{1,2,4,3,3}

}