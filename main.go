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
	bits   []bool
	hashes []maphash.Seed
}

func NewBloom(size int, hashCount int) *Bloom {
	hashes := make([]maphash.Seed, hashCount)
	for i := range hashes {
		hashes[i] = maphash.MakeSeed()
	}
	return &Bloom{
		bits:   make([]bool, size),
		hashes: hashes,
	}
}

func (b *Bloom) Add(word string) {
	for _, v := range b.generateHash(word) {
		b.bits[v] = true
	}
}

func (b *Bloom) Contains(word string) bool {
	for _, v := range b.generateHash(word) {
		if b.bits[v] != true {
			return false
		}
	}
	return true
}

func (b *Bloom) display(word string) {
	s := ""
	for _, v := range b.generateHash(word) {
		s += strconv.FormatUint(v, 10) + " "
	}
	fmt.Println(s)
}

func (b *Bloom) generateHash(word string) []uint64 {
	v := make([]uint64, 0, len(b.hashes))
	for _, sd := range b.hashes {
		v = append(v, maphash.String(sd, word)%uint64(len(b.bits)))
	}
	return v
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	b := NewBloom(100, 3)
	fmt.Println("Use set <word> | get <word>")
	fmt.Print(">> ")
	for scanner.Scan() {
		word := scanner.Text()
		parts := strings.Fields(word)
		if len(parts) < 2 && parts[0] != "exit" {
			fmt.Println("Use set <word> | get <word>")
			continue
		}
		switch parts[0] {
		case "set":
			b.Add(parts[1])
			b.display(parts[1])
			fmt.Println("Added in bloom")
		case "get":
			b.display(parts[1])
			if b.Contains(parts[1]) {
				fmt.Println("May be present ")
			} else {
				fmt.Println("Not Present ")
			}
		case "exit":
			return
		default:
			fmt.Println("Unknown command")
		}
		fmt.Println()
		fmt.Print(">> ")

	}

}
