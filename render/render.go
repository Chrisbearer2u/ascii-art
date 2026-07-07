package render

import (
	"ascii-art/validate"
	"errors"
	"fmt"
)

func RenderLine(word string, lineNum int, banner []string) error {
	//Loop through the input
	for j := 0; j < len(word); j++ {
		index := int(word[j]-32)*9 + lineNum

		//checking for non ascii art characters
		if !validate.IsValidIndex(index, len(banner)) {
			return errors.New("\ninvalid ascii art character")
		}
		//Print out the ascii art characters inputed
		fmt.Print(banner[index])
	}
	fmt.Println()
	return nil
}
