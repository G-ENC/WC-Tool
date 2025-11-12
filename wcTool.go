package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
)

type fileStatCounts struct {
	numberOfBytes      int64
	numberOfLines      int64
	numberOfWords      int64
	numberOfCharacters int64
}

// func statTaker(file *os.File) fileStatCounts{
// 	var numberOfBytes int64
// 	var numberOfLines int64
// 	var numberOfWords int64
// 	var numberOfCharacters int64

// }
func counter(file *os.File) fileStatCounts {

	var numberOfBytes int64
	var numberOfLines int64
	var numberOfWords int64
	var numberOfCharacters int64

	reader := bufio.NewReader(file)

	

	for {
		
		rune, byteSize, err := reader.ReadRune()

		if err != nil{ 
			if err == io.EOF{
				numberOfWords++
				break
			}else{
				log.Fatal(err)
			}
		}
		
		if rune == ' '{
			numberOfWords++
			
		}else{
			numberOfBytes += int64(byteSize)
		}
		if rune == '\n'{
			numberOfLines++
		
		}


	}
	return fileStatCounts{numberOfBytes: numberOfBytes, numberOfLines: numberOfLines, numberOfWords: numberOfWords, numberOfCharacters: numberOfCharacters}
}

func main() {

	
	mode := os.Args[1]
	fileName := ""
	
	if mode == "-c" || mode == "-m" || mode == "-w"{
		fileName = os.Args[2]
	}else{
		fileName = mode
	}


	file,err := os.Open(fileName)
	if err != nil{
		panic(err)
	}

	fileStats := counter(file)
	if mode == "-c"{
		fmt.Println(fileStats.numberOfBytes)
	}else if mode == "-l"{
		fmt.Println(fileStats.numberOfLines)
	}else if mode == "-w"{
		fmt.Println(fileStats.numberOfWords)
	}else if mode == "-m"{
		fmt.Println(fileStats.numberOfCharacters)
	}else{
		fmt.Println(fileStats.numberOfLines,fileStats.numberOfWords,fileStats.numberOfBytes)
	}
	// comment line
}
