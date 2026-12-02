func evalRPN(tokens []string) int {
	st := []int{}

	for _, t := range tokens {

		switch t {
			case "+", "-", "*", "/":
				b, a := st[len(st)-1], st[len(st)-2]
				st = st[:len(st)-2]

				switch t {
					case "+":
						a += b
					case "-":
						a -= b
					case "*":
						a *= b
					case "/":
						a /= b
				}

				st = append(st, a)
			
			default:
				val, _ := strconv.Atoi(t)
				st = append(st, val)
		}
		
	}
	return st[0]
}
