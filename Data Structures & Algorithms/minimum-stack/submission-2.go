type MinStack struct {
	stack [][2]int
}

func Constructor() MinStack {
	return MinStack{
		stack: [][2]int{},
	}
}

func (this *MinStack) Push(val int) {
	minVal := val
	if n := len(this.stack); n > 0 && this.stack[n-1][1] < minVal {
		minVal = this.stack[n-1][1]
	}
	this.stack = append(this.stack, [2]int{val, minVal})
}

func (this *MinStack) Pop() {
	this.stack = this.stack[:len(this.stack)-1]
}

func (this *MinStack) Top() int {
	return this.stack[len(this.stack)-1][0]
}

func (this *MinStack) GetMin() int {
	return this.stack[len(this.stack)-1][1]
}
