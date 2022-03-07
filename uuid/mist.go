///////////////////////////////////////////////////////////////////////////////
//
// Copyright (c) 2019-present ApulisAI Technology (Shenzhen) Incorporated. All Rights Reserved
//
//
// Distributed under the MIT License (http://opensource.org/licenses/MIT)
//
///////////////////////////////////////////////////////////////////////////////

package uuid

import (
	"crypto/rand"
	"math/big"
	"sync"
)

const saltBit = uint(8)                   // 随机因子二进制位数
const saltShift = uint(8)                 // 随机因子移位数
const increaseShift = saltBit + saltShift // 自增数移位数

type Mist struct {
	sync.Mutex       // 互斥锁
	increase   int64 // 自增数
	saltA      int64 // 随机因子一
	saltB      int64 // 随机因子二
}

// NewMist create mist instance
func NewMist() *Mist {
	mist := Mist{increase: 1}
	return &mist
}

// Generate generate uniq id
func (c *Mist) Generate() int64 {
	c.Lock()
	c.increase++
	// 获取随机因子数值 ｜ 使用真随机函数提高性能
	randA, _ := rand.Int(rand.Reader, big.NewInt(255))
	c.saltA = randA.Int64()
	randB, _ := rand.Int(rand.Reader, big.NewInt(255))
	c.saltB = randB.Int64()
	// 通过位运算实现自动占位
	mist := int64((c.increase << increaseShift) | (c.saltA << saltShift) | c.saltB)
	c.Unlock()
	return mist
}
