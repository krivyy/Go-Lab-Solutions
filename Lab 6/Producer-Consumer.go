//Producer-Consumer.go Template Code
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
// Created: 5/11/2026
// Modified by: Terry
// Description: producers and consumers share a buffered channel, waiting when it is full or empty
// Issues:
// Helped by: C00259228, Shadrach (C00298390) and Isabel (C00303465)
// Helped: Shadrach (C00298390) and Isabel (C00303465)
// --------------------------------------------

package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Producer: makes 5 items and puts each into the buffer.
// Waits if the buffer is full.
func produce(id int, buffer chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 5; i++ {
		item := rand.Intn(100)
		time.Sleep(time.Duration(item) * time.Millisecond)
		buffer <- item
		fmt.Println("Producer", id, "produced", item)
	}
	fmt.Println("Producer", id, "finished")
}

// Consumer: takes items out of the buffer until it is closed and empty.
// Waits if the buffer is empty.
func consume(id int, buffer chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for item := range buffer {
		time.Sleep(time.Duration(item) * time.Millisecond)
		fmt.Println("Consumer", id, "consumed", item)
	}
	fmt.Println("Consumer", id, "finished")
}

func main() {
	var producerWG, consumerWG sync.WaitGroup
	buffer := make(chan int, 5) // shared buffer, holds 5 items

	for i := 0; i < 5; i++ {
		producerWG.Add(1)
		consumerWG.Add(1)
		go produce(i, buffer, &producerWG)
		go consume(i, buffer, &consumerWG)
	}

	producerWG.Wait() // wait for all producers to finish
	close(buffer)     // tell consumers no more items are coming
	consumerWG.Wait() // wait for consumers to empty the buffer
}
