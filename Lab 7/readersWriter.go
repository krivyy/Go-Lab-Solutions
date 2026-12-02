//readersWriter.go Template Code
//Copyright (C) 2026 Terry Huynh

// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

// --------------------------------------------
// Author: Terry Huynh (C00300806)
// Created: 2/12/2026
// Modified by: Terry
// Issues:
// Helped by: C00259228, Shadrach (C00298390) and Isabel (C00303465)
// Helped: Shadrach (C00298390) and Isabel (C00303465)
// --------------------------------------------

package main

import (
	"fmt"
	"sync"
	"time"
)

var data int
var count int
var rMutex sync.Mutex
var writerMutex sync.Mutex

func reader(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 3; i++ {
		rMutex.Lock()
		count++
		if count == 1 { // first reader in locks out writers
			writerMutex.Lock()
		}
		rMutex.Unlock()

		fmt.Println("Reader", id, "read", data)
		time.Sleep(100 * time.Millisecond)

		rMutex.Lock()
		count--
		if count == 0 {
			writerMutex.Unlock()
		}
		rMutex.Unlock()
	}
}

func writer(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 3; i++ {
		writerMutex.Lock()

		data++
		fmt.Println("Writer", id, "wrote", data)
		time.Sleep(100 * time.Millisecond)

		writerMutex.Unlock()
	}
}

func main() {
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go reader(i, &wg)
	}
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go writer(i, &wg)
	}
	wg.Wait()
}
