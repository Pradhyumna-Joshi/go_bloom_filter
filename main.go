package main

import (
	"bufio"
	"fmt"
	"hash/maphash"
	"os"
	"strconv"
	"strings"
)

type Bloom struct {
	arr    [100]int
	hashes []maphash.Seed
}

func (b *Bloom) set(word string) {

	for _, sd := range b.hashes {
		a := int(maphash.String(sd, word))
		b.arr[AbsInt(a%100)] = 1
	}
}

func (b *Bloom) get(word string) bool {
	var v []int
	for _, sd := range b.hashes {
		a := int(maphash.String(sd, word))
		v = append(v, AbsInt(a%100))
	}

	for _, value := range v {
		if b.arr[value] != 1 {
			return false
		}
	}
	return true
}

func (b *Bloom) display(word string) {
	s := ""
	for _, sd := range b.hashes {
		a := int(maphash.String(sd, word))
		s += strconv.Itoa(AbsInt(a%100)) + " "
	}
	fmt.Println(s)
}

func AbsInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	s1 := maphash.MakeSeed()
	s2 := maphash.MakeSeed()
	b := Bloom{
		hashes: []maphash.Seed{s1, s2},
	}
	for {
		if scanner.Scan() {
			word := scanner.Text()
			parts := strings.Split(word, " ")
			switch parts[0] {
			case "set":
				b.set(parts[1])
				b.display(parts[1])
				fmt.Println("Added in bloom ")
			case "get":
				b.display(parts[1])
				if b.get(parts[1]) {
					fmt.Println("May be present ")
				} else {
					fmt.Println("Not Present ")
				}
			}

		}
	}

}
