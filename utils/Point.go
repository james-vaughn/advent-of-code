package utils

type Point struct {
	X, Y int
}

func (p Point) Add(p2 Point) Point {
	return Point{
		p.X + p2.X,
		p.Y + p2.Y,
	}
}

func (p Point) Sub(p2 Point) Point {
	return Point{
		p.X - p2.X,
		p.Y - p2.Y,
	}
}

func (p Point) Mult(n int) Point {
	return Point{
		p.X * n,
		p.Y * n,
	}
}

func (p Point) Div(n int) Point {
	return Point{
		p.X / n,
		p.Y / n,
	}
}
