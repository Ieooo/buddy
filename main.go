package main

import (
	"fmt"
	"sync"
)

type Block struct {
	Address uint64

	Prev *Block
	Next *Block
}

type Allocter struct {
	bitMap   []byte
	FreeList []*Block
	mutex    sync.Mutex
}

func NewAllocter(bitMap []byte, level uint64) *Allocter {
	allocter := &Allocter{
		bitMap:   bitMap,
		FreeList: make([]*Block, level),
		mutex:    sync.Mutex{},
	}
	// 0: free, 1: used
	for i, b := range bitMap {
		for j := 0; j < 8; j++ {
			if (b & (1 << j)) == 0 {
				allocter.setFreeBlock(uint64(i)*8+uint64(j), 0)
			}
		}
	}
	return allocter
}

func (a *Allocter) setFreeBlock(addr uint64, level int) {
	block := &Block{
		Address: addr,
		Prev:    nil,
		Next:    a.FreeList[level],
	}
	// 寻找是否有伙伴块，进行合并
	var findBuddy bool
	var buddyAddr uint64
	if addr%(1<<(level+1)) == 0 {
		buddyAddr = addr + 1<<level
	} else {
		buddyAddr = addr - 1<<level
	}
	for p := a.FreeList[level]; p != nil; p = p.Next {
		if p.Address == buddyAddr {
			if p.Prev == nil {
				a.FreeList[level] = p.Next
			} else {
				p.Prev.Next = p.Next
			}
			a.setFreeBlock(addr&^(uint64(1)<<(level+1)-1), level+1)
			findBuddy = true
			break
		}
	}
	if !findBuddy {
		if a.FreeList[level] != nil {
			a.FreeList[level].Prev = block
		}
		a.FreeList[level] = block
	}
}

func (a *Allocter) getFreeBlock(level int) (uint64, uint64) {
	// 从level开始向上级查找
	for i := level; i < len(a.FreeList); i++ {
		if a.FreeList[i] == nil {
			continue
		}
		block := a.FreeList[i]
		a.FreeList[i] = block.Next
		// 拆分
		for j := i; j > level; j-- {
			a.setFreeBlock(block.Address+uint64(1<<(j-1)), j-1)
		}
		return block.Address, 1 << level
	}
	return 0, 0
}

func (a *Allocter) setBitamp(addr, size uint64, value uint8) {
	startByteIdx := addr / 8
	endByteIdx := startByteIdx + (size-startByteIdx*8)/8
	for i := startByteIdx; i <= endByteIdx; i++ {
		if value == 0 {
			a.bitMap[i] &= 0
		} else {
			a.bitMap[i] |= 0xff
		}
	}
	if startByteIdx*8 != addr {
		if value == 0 {
			a.bitMap[startByteIdx-1] &= uint8(1)<<(8-(startByteIdx*8-addr)) - 1
		} else {
			a.bitMap[startByteIdx-1] |= uint8(1) << ^((8 - (8 - (startByteIdx*8 - addr))) - 1)
		}
	}
	if endByteIdx*8 != addr+size {
		if value == 0 {
			a.bitMap[endByteIdx+1] &= uint8(1) << ^((8 - (8 - (addr + size - endByteIdx*8))) - 1)
		} else {
			a.bitMap[endByteIdx+1] |= uint8(1)<<(8-(addr+size-endByteIdx*8)) - 1
		}
	}
}

func (a *Allocter) Alloc(size uint64) (uint64, uint64) {
	if size == 0 {
		return 0, 0
	}
	// 对size进行2^n对齐
	level := 0
	for (1 << level) < size {
		level++
	}
	a.mutex.Lock()
	defer a.mutex.Unlock()
	addr, size := a.getFreeBlock(level)
	a.setBitamp(addr, size, 1)
	return addr, size
}

func (a *Allocter) Free(addr, size uint64) {
	if size == 0 {
		return
	}
	// 对size进行2^n对齐
	level := 0
	for (1 << level) <= size {
		level++
	}
	level--
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.setFreeBlock(addr, level)
	a.setBitamp(addr, size, 0)
}

func (a *Allocter) Show() {
	for i, block := range a.FreeList {
		count := 0
		for b := block; b != nil; b = b.Next {
			count++
		}
		fmt.Printf("%d\t: %d blocks  ", 1<<i, count)
		for b := block; b != nil; b = b.Next {
			count++
			fmt.Printf("-->[%d]", b.Address)
		}
		fmt.Println()
	}
}

func main() {
	bitmap := make([]byte, 1024)
	allocter := NewAllocter(bitmap, 20)
	fmt.Printf("init\n")
	allocter.Show()
	addr, size := allocter.Alloc(10)
	fmt.Printf("allocate [%d - %d]\n", addr, addr+10)
	allocter.Show()
	allocter.Free(addr, size)
	fmt.Printf("free [%d - %d]\n", addr, addr+10)
	allocter.Show()
}
