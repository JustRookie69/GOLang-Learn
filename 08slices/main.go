package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("we gotta do slices")

	var fruitList = []string{"mango", "kiwi", "Strawbery"}
	fmt.Printf("type of fruitList is %T \n", fruitList)

	highScores := make([]int, 4) //type and size

	highScores[0] = 7
	highScores[1] = 2
	highScores[2] = 5
	highScores[3] = 1

	//highScores[4] = x will lead us to error as we have predefined memory BUT

	highScores = append(highScores, 2, 3)
	fmt.Println("so the High Scores are", highScores)

	sort.Ints(highScores)
	fmt.Println("Sorted High Scores are: ", highScores, "is Sorted:", sort.IntsAreSorted(highScores))

}
