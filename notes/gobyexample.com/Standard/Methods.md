- A method is function with a receiver. Where 'r rect()' in: func (r rect) area() int. It means area belongs to the rect() type.

	- Syntax:
		- type rect struct {
			width int
			height int
		}
		
		- func(r* rect) area() int {
			return height * width
		}
		
		- rect1 = {width: 5, height: 2}
		- area1 := rect1.area()