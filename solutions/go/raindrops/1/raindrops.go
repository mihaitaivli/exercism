package raindrops

import "fmt"

func Convert(number int) string {
	var hasThreeAsFactor = number%3 == 0
	var hasFiveAsFactor = number%5 == 0
	var hasSevenAsFactor = number%7 == 0

	var reply string = ""

	if hasThreeAsFactor {
		reply += "Pling"
	}

	if hasFiveAsFactor {
		reply += "Plang"
	}

	if hasSevenAsFactor {

		reply += "Plong"
	}

	if hasThreeAsFactor || hasFiveAsFactor || hasSevenAsFactor {
		return reply
	}

	return fmt.Sprint(number)
}
