package main

import (
	"math/rand"
)

type RandomizedSet struct {
	data    []int
	posHash map[int]int
}

func Constructor() RandomizedSet {
	return RandomizedSet{
		data:    make([]int, 0),
		posHash: make(map[int]int),
	}
}

func (this *RandomizedSet) Insert(val int) bool {
	if _, exists := this.posHash[val]; !exists { // 新元素
		this.data = append(this.data, val)
		this.posHash[val] = len(this.data) - 1
		return true
	}

	return false
}

func (this *RandomizedSet) Remove(val int) bool {
	if _, exists := this.posHash[val]; !exists {
		return false
	}

	pos := this.posHash[val]
	this.data[pos] = this.data[len(this.data)-1]
	this.data = this.data[:len(this.data)-1]
	if pos < len(this.data) {
		this.posHash[this.data[pos]] = pos
	}

	delete(this.posHash, val)
	return true
}

func (this *RandomizedSet) GetRandom() int {
	pos := rand.Intn(len(this.data))
	return this.data[pos]
}

func main() {

}
