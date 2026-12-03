func asteroidCollision(asteroids []int) []int {
	st := []int{}

	for _, a := range asteroids {
		alive := true
		
		for alive && a < 0 && len(st) > 0 && st[len(st)-1] > 0 {

			top := st[len(st)-1]
			if top <= -a { // top is smaller or equal: it explodes
				st = st[:len(st)-1]
			}
			if top >= -a { // top is bigger or equal: the new one explodes
				alive = false
			}
		}
		if alive {
			st = append(st, a)
		}
	}
	return st
}