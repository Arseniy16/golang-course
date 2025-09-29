package main

import (
	"fmt"
	"os"
	"strings"
)

var loremString = `Lorem ipsum dolor sit amet, consectetur adipiscing elit. 
In efficitur pulvinar iaculis. Sed dictum luctus porta. 
Class aptent taciti sociosqu ad litora torquent per conubia nostra, per inceptos himenaeos. 
Suspendisse potenti. Donec tincidunt dignissim commodo. 
Proin a ex nulla. Cras tellus felis, dictum eget rhoncus sit amet, sagittis ut diam. 
Etiam scelerisque faucibus lacinia. Nulla mollis mi eu diam viverra, semper tincidunt nulla imperdiet. 
In pharetra tincidunt orci, at euismod leo lobortis sit amet. 
Praesent lectus nisi, varius eget mattis sit amet, maximus nec diam. 
Proin sodales mi ut ligula egestas sollicitudin. Duis venenatis sagittis faucibus.`

func main() {
	proposals := strings.Split(loremString, ".")
	fmt.Printf("lorem contains %s proposals\n", len(proposals))
	fmt.Printf("first proposal in default:\t%s\n", proposals[0])
	fmt.Printf("first proposal in upper:\t%s\n", strings.ToUpper(proposals[0]))
	fmt.Printf("first proposal in lower:\t%s\n", strings.ToLower(proposals[0]))
	fmt.Printf("first proposal has `lorem`:\t%t\n", strings.Contains(proposals[0], "lorem"))
	fmt.Printf("first proposal has `LOREM`:\t%t\n", strings.Contains(strings.ToLower(proposals[0]), strings.ToLower("LOREM")))

	someInputPassword := " some@passwd secret\t"
	fmt.Printf("source password:\t'%s'\n", someInputPassword)
	fmt.Printf("trim password:\t'%s'\n", strings.TrimSpace(someInputPassword))

	directories := []string{
		os.Getenv("GOROOT"),
		os.Getenv("HOME"),
		os.Getenv("PWD"),
		os.Getenv("_"),
	}
	for _, dir := range directories {
		fmt.Printf("%s:\t%t\n", dir, strings.HasPrefix(dir, "/Users"))
	}

}
