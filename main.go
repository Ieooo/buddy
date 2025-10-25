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
	addr := uint64(0)
	size := uint64(0)
	for i, b := range bitMap {
		if b == 0 {
			size += 8
		} else {
			for j := 0; j < 8; j++ {
				if (b & (1 << j)) == 0 {
					size++
				} else if size > 0 {
					allocter.setFreeBlock(addr, size+uint64(j))
					size = 0
					addr = uint64(i)*8 + uint64(j) + 1
				} else {
					size = 0
					addr = uint64(i)*8 + uint64(j) + 1
				}
			}
		}
	}
	if size != 0 {
		allocter.setFreeBlock(addr, size)
	}
	return allocter
}

func (a *Allocter) setFreeBlock(addr, size uint64) {
	if size == 0 {
		return
	}
	level := 0
	for (1 << level) <= size {
		level++
	}
	level--
	block := &Block{
		Address: addr,
		Prev:    nil,
		Next:    a.FreeList[level],
	}
	if a.FreeList[level] != nil {
		a.FreeList[level].Prev = block
	}
	a.FreeList[level] = block
	remain := size - (1 << level)
	if remain > 0 {
		a.setFreeBlock(addr+(1<<level), remain)
	}
}

func (a *Allocter) getFreeBlock(size uint64) (uint64, uint64) {
	level := 0
	for (1 << level) < size {
		level++
	}
	for i := level; i < len(a.FreeList); i++ {
		if a.FreeList[i] == nil {
			continue
		}
		block := a.FreeList[i]
		a.FreeList[i] = block.Next
		// 拆分
		if level < i {
			remainLen := uint64(1)<<i - uint64(1<<level)
			a.setFreeBlock(block.Address+uint64(remainLen), remainLen)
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
	a.mutex.Lock()
	defer a.mutex.Unlock()
	addr, size := a.getFreeBlock(size)
	a.setBitamp(addr, size, 1)
	return addr, size
}

func (a *Allocter) Free(addr uint64, length uint64) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.setFreeBlock(addr, length)
	a.setBitamp(addr, length, 0)
}

func (a *Allocter) Show() {
	for i, block := range a.FreeList {
		count := 0
		for b := block; b != nil; b = b.Next {
			count++
		}
		fmt.Printf("%d\t: %d blocks\n", 1<<i, count)
	}
}

func main() {
	bitmap := make([]byte, 1024)
	allocter := NewAllocter(bitmap, 15)
	fmt.Printf("init\n")
	allocter.Show()
	addr, size := allocter.Alloc(10)
	fmt.Printf("allocate [%d - %d]\n", addr, addr+10)
	allocter.Show()
	allocter.Free(addr, size)
	fmt.Printf("free [%d - %d]\n", addr, addr+10)
	allocter.Show()
}
