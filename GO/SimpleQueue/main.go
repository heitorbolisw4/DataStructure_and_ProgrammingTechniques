package main

import "fmt"

type Queue []int

// Enqueue adds an element to the rear of the queue
func (q *Queue) Enqueue(value int) {
	*q = append(*q, value)
}

func (q *Queue) Dequeue() (int, error) {
	// verifico se queue está vazia
	if q.IsEmpty() {
		return 0, fmt.Errorf("Empty queue")
	}
	value := (*q)[0]

	*q = (*q)[1:]

	return value, nil
}

func (q *Queue) IsEmpty() bool {
	return len(*q) == 0
}

func (q *Queue) CheckFront() int {
	if q.IsEmpty() {
		return 0
	}
	return (*q)[0]
}
func (q *Queue) Size() int {

	return len(*q)
}

func (q *Queue) PrintQueue() {
	if q.IsEmpty() {
		fmt.Println("Queue is Empty")
		return
	}
	for _, item := range *q {
		fmt.Printf("%d ", item)
	}
	fmt.Println()

}

func main() {
	queue := Queue{}
	n1 := 10
	n2 := 20
	n3 := 15
	n4 := 35

	queue.Enqueue(n1)
	queue.Enqueue(n2)
	queue.Enqueue(n3)
	queue.Enqueue(n4)

	queue.Dequeue()
	queue.Dequeue()

	queue.PrintQueue()
	size := queue.Size()
	front := queue.CheckFront()

	if front == 0 {
		fmt.Println("Queue is Empty")
	} else {
		fmt.Printf("First value: %d\n", front)
	}

	fmt.Printf("Queue size: %d", size)
}
