package main

import "fmt"

type Node struct {
	Valor   int
	Proximo *Node
}

type Queue struct {
	Inicio  *Node
	Fim     *Node
	Tamanho int
}

// verifico se a fila esta vazia
func (q *Queue) IsEmpty() bool {
	return q.Tamanho == 0
}

// adiciono informação à fila
func (q *Queue) Enqueue(valor int) {
	novoNode := &Node{
		Valor:   valor,
		Proximo: nil,
	}
	if q.IsEmpty() {
		q.Inicio = novoNode
		q.Fim = novoNode
	} else {
		q.Fim.Proximo = novoNode
		q.Fim = novoNode
	}
	q.Tamanho++
}

func (q *Queue) Dequeue() (int, bool) {
	if q.IsEmpty() {
		return 0, false
	}
	valorRemovido := q.Inicio.Valor

	q.Inicio = q.Inicio.Proximo
	q.Tamanho--
	if q.IsEmpty() {
		q.Fim = nil
	}
	return valorRemovido, true
}

func main() {
	fila := Queue{}

	fila.Enqueue(10)
	fila.Enqueue(20)
	fila.Enqueue(30)

	fmt.Println(fila.Dequeue())
	fmt.Println(fila.Dequeue())

	fila.Enqueue(40)

	fmt.Println(fila.Dequeue())
	fmt.Println(fila.Dequeue())
	fmt.Println(fila.Dequeue())
}
